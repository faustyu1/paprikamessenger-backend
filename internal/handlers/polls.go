package handlers

import (
	"net/http"
	"paprika-backend/internal/database"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetPoll(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	pollID := c.Param("id")
	var poll models.Poll
	if err := database.DB.Preload("Options").First(&poll, pollID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Poll not found"})
	}

	var votes []models.PollVote
	database.DB.Where("poll_id = ? AND user_id = ?", poll.ID, userID).Find(&votes)
	votedOptions := make(map[uint]bool)
	for _, v := range votes {
		votedOptions[v.OptionID] = true
	}

	for i := range poll.Options {
		poll.Options[i].IsVotedByMe = votedOptions[poll.Options[i].ID]
	}

	return c.JSON(http.StatusOK, poll)
}

func VotePoll(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	pollID := c.Param("id")
	var req struct {
		OptionID uint `json:"option_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	var poll models.Poll
	if err := database.DB.First(&poll, pollID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Poll not found"})
	}
	if poll.IsClosed {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Poll is closed"})
	}

	// Toggle vote
	var existing models.PollVote
	if err := database.DB.Where("poll_id = ? AND user_id = ? AND option_id = ?", pollID, userID, req.OptionID).First(&existing).Error; err == nil {
		database.DB.Delete(&existing)
		database.DB.Model(&models.PollOption{}).Where("id = ?", req.OptionID).
			UpdateColumn("votes_count", gorm.Expr("votes_count - 1"))
	} else {
		if !poll.IsMultiple {
			var prevVote models.PollVote
			if database.DB.Where("poll_id = ? AND user_id = ?", pollID, userID).First(&prevVote).Error == nil {
				database.DB.Delete(&prevVote)
				database.DB.Model(&models.PollOption{}).Where("id = ?", prevVote.OptionID).
					UpdateColumn("votes_count", gorm.Expr("votes_count - 1"))
			}
		}
		database.DB.Create(&models.PollVote{PollID: poll.ID, OptionID: req.OptionID, UserID: userID})
		database.DB.Model(&models.PollOption{}).Where("id = ?", req.OptionID).
			UpdateColumn("votes_count", gorm.Expr("votes_count + 1"))
	}

	return GetPoll(c)
}
