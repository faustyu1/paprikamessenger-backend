package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"

	"paprika-backend/internal/database"
	"paprika-backend/internal/media"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
)

const (
	maxImageSize  = 10 << 20  // 10 MB
	maxVoiceSize  = 10 << 20  // 10 MB
	maxVideoSize  = 50 << 20  // 50 MB
	maxStickerSize = 2 << 20  // 2 MB
)

// magic byte signatures
var (
	sigGIF  = []byte("GIF8")
	sigJPEG = []byte{0xFF, 0xD8}
	sigPNG  = []byte{0x89, 0x50, 0x4E, 0x47}
	sigWebP = []byte("RIFF")
	sigMP4  = []byte("ftyp") // at offset 4
)

func readMagicBytes(fh *multipart.FileHeader) ([]byte, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, 12)
	io.ReadFull(f, buf)
	return buf, nil
}

func hasGIFSignature(magic []byte) bool {
	return bytes.HasPrefix(magic, sigGIF)
}

func hasImageSignature(magic []byte) bool {
	return bytes.HasPrefix(magic, sigJPEG) ||
		bytes.HasPrefix(magic, sigPNG) ||
		bytes.HasPrefix(magic, sigWebP)
}

func hasVideoSignature(magic []byte) bool {
	// MP4/M4A ftyp box is at offset 4
	if len(magic) >= 8 {
		return bytes.Equal(magic[4:8], sigMP4)
	}
	return false
}

func hasAudioSignature(magic []byte) bool {
	// M4A (MPEG-4 audio) — same ftyp box as MP4
	// MP3 — 0xFF 0xFB or ID3 tag
	if len(magic) >= 8 && bytes.Equal(magic[4:8], sigMP4) {
		return true
	}
	if len(magic) >= 3 && (bytes.HasPrefix(magic, []byte("ID3")) ||
		(magic[0] == 0xFF && (magic[1]&0xE0) == 0xE0)) {
		return true
	}
	return false
}

func CreateStickerPackByUser(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	name := c.FormValue("name")
	title := c.FormValue("title")
	if name == "" || title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name and title required"})
	}
	if len(name) > 64 || len(title) > 128 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name/title too long"})
	}

	pack := models.StickerPack{
		Name:       name,
		Title:      title,
		CreatorID:  userID,
		IsOfficial: false,
	}
	if err := database.DB.Create(&pack).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to create sticker pack", err, "Failed to create sticker pack")
	}
	return c.JSON(http.StatusOK, pack)
}

func UploadSticker(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	packID := c.FormValue("pack_id")
	emoji := c.FormValue("emoji")

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}
	if file.Size > maxStickerSize {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Sticker too large (max 2 MB)"})
	}

	magic, err := readMagicBytes(file)
	if err != nil || (!hasImageSignature(magic) && !hasGIFSignature(magic)) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid file type — only images and GIFs allowed"})
	}

	var pack models.StickerPack
	if err := database.DB.Where("id = ? AND creator_id = ?", packID, userID).First(&pack).Error; err != nil {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "Pack not found or access denied"})
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to upload sticker", err, "Upload failed")
	}
	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get sticker URL", err, "Upload failed")
	}

	sticker := models.Sticker{
		PackID:   pack.ID,
		FileURL:  fileURL,
		Emoji:    emoji,
		Width:    512,
		Height:   512,
		FileSize: int(file.Size),
	}
	if err := database.DB.Create(&sticker).Error; err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to save sticker", err, "Failed to save sticker")
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"sticker": sticker})
}

func UploadGif(c echo.Context) error {
	if _, err := getUserID(c); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}
	if file.Size > maxImageSize {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File too large (max 10 MB)"})
	}

	magic, err := readMagicBytes(file)
	if err != nil || !hasGIFSignature(magic) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid file — only GIF allowed"})
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to upload GIF", err, "Upload failed")
	}
	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get GIF URL", err, "Upload failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"url": fileURL})
}

func UploadVoiceMessage(c echo.Context) error {
	if _, err := getUserID(c); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}
	if file.Size > maxVoiceSize {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File too large (max 10 MB)"})
	}

	magic, err := readMagicBytes(file)
	if err != nil || !hasAudioSignature(magic) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid file — only audio allowed"})
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to upload voice", err, "Upload failed")
	}
	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get voice URL", err, "Upload failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"url": fileURL})
}

func UploadVideoCircle(c echo.Context) error {
	if _, err := getUserID(c); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File required"})
	}
	if file.Size > maxVideoSize {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "File too large (max 50 MB)"})
	}

	magic, err := readMagicBytes(file)
	if err != nil || !hasVideoSignature(magic) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid file — only MP4 video allowed"})
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to upload video", err, "Upload failed")
	}
	fileURL, err := media.GetPresignedURL(filename)
	if err != nil {
		return logAndReturnError(c, http.StatusInternalServerError, "Failed to get video URL", err, "Upload failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"url": fileURL})
}
