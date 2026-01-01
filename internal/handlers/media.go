package handlers

import (
	"net/http"
	"paprika-backend/internal/media"

	"github.com/labstack/echo/v4"
)

// UploadMedia handles multipart file upload
func UploadMedia(c echo.Context) error {
	// 1. Get file from request
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "No file uploaded"})
	}

	// 2. Save file
	filename, err := media.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save file: " + err.Error()})
	}

	// 3. Return URL (Relative path to our GetMedia handler)
	return c.JSON(http.StatusOK, map[string]string{
		"url": "/media/" + filename,
	})
}

// GetMedia redirects to a temporary presigned S3 URL
func GetMedia(c echo.Context) error {
	filename := c.Param("filename")
	
	url, err := media.GetPresignedURL(filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to generate link"})
	}

	return c.Redirect(http.StatusTemporaryRedirect, url)
}

// CheckS3Handler checks S3 connection
func CheckS3Handler(c echo.Context) error {
	if err := media.CheckConnection(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"status": "error",
			"error":  err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
		"message": "S3 connection successful",
	})
}


