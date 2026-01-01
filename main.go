package main

import (
	"log"
	"net/http"
	"os"

	"paprika-backend/internal/database"
	"paprika-backend/internal/handlers"
	"paprika-backend/internal/media"
	"paprika-backend/internal/models"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Initialize Database
	database.Connect()
	database.AutoMigrate(&models.User{}, &models.Bot{}, &models.Story{}, &models.Chat{}, &models.Message{}, &models.ChatMember{})

	// Initialize Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Routes
	e.POST("/register", handlers.Register)
	e.POST("/login", handlers.Login)
	e.GET("/ws", handlers.WebSocketHandler)
	
	// Bot API
	e.POST("/bots/create", handlers.CreateBot) // Should be protected
	e.POST("/bot/:token/webhook", handlers.BotWebhook)

	// Media API
	media.Init()
	e.POST("/media/upload", handlers.UploadMedia)
	e.GET("/media/:filename", handlers.GetMedia) // Handles /media/{uuid}
	e.GET("/media/check", handlers.CheckS3Handler)

	// Stories API
	e.POST("/stories", handlers.CreateStory)
	e.GET("/stories", handlers.GetStories)

	// User API
	e.GET("/users/search", handlers.SearchUsers)
	e.GET("/users/:id", handlers.GetUserProfile)
	e.GET("/me", handlers.GetMyProfile)
	e.POST("/me/profile", handlers.UpdateProfile)
	e.POST("/me/avatar", handlers.UploadAvatar)

	// Chat API (Groups/Channels)
	e.POST("/chats", handlers.CreateChat)
	e.GET("/chats", handlers.GetChats)
	e.GET("/chats/:id", handlers.GetChat)
	e.POST("/chats/:id/members", handlers.AddChatMember)
	e.POST("/chats/:id/read", handlers.MarkChatRead)
	e.POST("/chats/:id/messages", handlers.SendMessage)
	e.GET("/chats/:id/messages", handlers.GetChatMessages)

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Paprika Messenger Backend is Running")
	})

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}
