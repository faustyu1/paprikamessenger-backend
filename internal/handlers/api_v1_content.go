package handlers

import (
	"net/http"
	"time"

	"paprika-backend/internal/database"
	"paprika-backend/internal/media"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func V1GetStories(c echo.Context) error {
	stories, err := listActiveStories()
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "STORIES_LOAD_FAILED", "Failed to load stories")
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "private, max-age=15")
	return v1OK(c, map[string]interface{}{"stories": stories})
}

func V1CreateStory(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	req := new(CreateStoryRequest)
	if err := c.Bind(req); err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_STORY_REQUEST", "Invalid request")
	}

	story := models.Story{
		UserID:    userID,
		MediaURL:  req.MediaURL,
		MediaType: req.MediaType,
		Caption:   req.Caption,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}
	if err := database.DB.Create(&story).Error; err != nil {
		return v1Error(c, http.StatusInternalServerError, "STORY_CREATE_FAILED", "Failed to create story")
	}
	database.DB.Preload("User").First(&story, story.ID)
	return v1OK(c, story)
}

func V1UploadMedia(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return v1Error(c, http.StatusBadRequest, "MEDIA_MISSING", "No file uploaded")
	}

	filename, err := media.SaveFile(file)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "MEDIA_SAVE_FAILED", "Failed to save file")
	}

	return v1OK(c, map[string]interface{}{"url": "/media/" + filename})
}

func V1CheckS3Handler(c echo.Context) error {
	if err := media.CheckConnection(); err != nil {
		return v1Error(c, http.StatusInternalServerError, "MEDIA_CHECK_FAILED", err.Error())
	}
	return v1OK(c, map[string]interface{}{"status": "ok", "message": "S3 connection successful"})
}

func V1GetPoll(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	poll, err := loadPollForUser(c.Param("id"), userID)
	if err != nil {
		return v1Error(c, http.StatusNotFound, "POLL_NOT_FOUND", "Poll not found")
	}
	return v1OK(c, poll)
}

func V1VotePoll(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return v1Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
	}

	pollID := c.Param("id")
	var req struct {
		OptionID uint `json:"option_id"`
	}
	if err := c.Bind(&req); err != nil {
		return v1Error(c, http.StatusBadRequest, "INVALID_POLL_VOTE", "Invalid request")
	}

	var poll models.Poll
	if err := database.DB.First(&poll, pollID).Error; err != nil {
		return v1Error(c, http.StatusNotFound, "POLL_NOT_FOUND", "Poll not found")
	}
	if poll.IsClosed {
		return v1Error(c, http.StatusBadRequest, "POLL_CLOSED", "Poll is closed")
	}

	var existing models.PollVote
	if err := database.DB.Where("poll_id = ? AND user_id = ? AND option_id = ?", pollID, userID, req.OptionID).First(&existing).Error; err == nil {
		database.DB.Delete(&existing)
		database.DB.Model(&models.PollOption{}).Where("id = ?", req.OptionID).UpdateColumn("votes_count", gorm.Expr("votes_count - 1"))
	} else {
		if !poll.IsMultiple {
			var prevVote models.PollVote
			if database.DB.Where("poll_id = ? AND user_id = ?", pollID, userID).First(&prevVote).Error == nil {
				database.DB.Delete(&prevVote)
				database.DB.Model(&models.PollOption{}).Where("id = ?", prevVote.OptionID).UpdateColumn("votes_count", gorm.Expr("votes_count - 1"))
			}
		}
		database.DB.Create(&models.PollVote{PollID: poll.ID, OptionID: req.OptionID, UserID: userID})
		database.DB.Model(&models.PollOption{}).Where("id = ?", req.OptionID).UpdateColumn("votes_count", gorm.Expr("votes_count + 1"))
	}

	updatedPoll, err := loadPollForUser(pollID, userID)
	if err != nil {
		return v1Error(c, http.StatusInternalServerError, "POLL_REFRESH_FAILED", "Failed to load updated poll")
	}
	return v1OK(c, updatedPoll)
}

func loadPollForUser(pollID string, userID uint) (models.Poll, error) {
	var poll models.Poll
	if err := database.DB.Preload("Options").First(&poll, pollID).Error; err != nil {
		return models.Poll{}, err
	}

	var votes []models.PollVote
	database.DB.Where("poll_id = ? AND user_id = ?", poll.ID, userID).Find(&votes)
	votedOptions := make(map[uint]bool)
	for _, vote := range votes {
		votedOptions[vote.OptionID] = true
	}
	for i := range poll.Options {
		poll.Options[i].IsVotedByMe = votedOptions[poll.Options[i].ID]
	}
	return poll, nil
}
