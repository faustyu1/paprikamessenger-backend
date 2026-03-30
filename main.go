package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"paprika-backend/internal/auth"
	"paprika-backend/internal/cache"
	"paprika-backend/internal/database"
	"paprika-backend/internal/fcm"
	"paprika-backend/internal/handlers"
	"paprika-backend/internal/logger"
	"paprika-backend/internal/media"
	"paprika-backend/internal/middleware"
	"paprika-backend/internal/monitoring"
	"paprika-backend/internal/validation"
	"paprika-backend/migrations"

	sentryecho "github.com/getsentry/sentry-go/echo"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		os.Stderr.WriteString("Warning: .env file not found, using system environment variables\n")
	}

	// Initialize Logger
	logger.Init()
	defer logger.Sync()

	// Initialize Sentry
	if err := monitoring.InitSentry(); err != nil {
		logger.Log.Warn("Sentry initialization failed", zap.Error(err))
	}
	defer monitoring.FlushSentry()

	// Validate required environment variables
	requiredEnvVars := []string{"JWT_SECRET", "DB_HOST", "DB_USER", "DB_PASSWORD", "DB_NAME"}
	for _, envVar := range requiredEnvVars {
		if os.Getenv(envVar) == "" {
			logger.Log.Fatal("Missing required environment variable",
				zap.String("variable", envVar))
		}
	}

	// Initialize Database
	database.Connect()
	
	// Run Database Migrations
	sqlDB, err := database.DB.DB()
	if err != nil {
		logger.Log.Fatal("Failed to get database instance for migrations",
			zap.Error(err))
	}
	if err := migrations.Run(sqlDB); err != nil {
		logger.Log.Fatal("Failed to run database migrations",
			zap.Error(err))
	}
	logger.Log.Info("Database migrations completed successfully")

	// Initialize Cache (Redis)
	cache.Init()

	// Initialize Media Service
	media.Init()

	// Initialize Firebase Cloud Messaging
	if err := fcm.Init(); err != nil {
		logger.Log.Warn("FCM initialization failed, push notifications will be disabled",
			zap.Error(err))
	}

	// Initialize Auth (panics if JWT_SECRET is empty)
	auth.Init(os.Getenv("JWT_SECRET"))

	// Initialize Validator
	validation.Init()

	// Background cleanup of expired messages
	go func() {
		for range time.NewTicker(10 * time.Minute).C {
			database.DB.Exec("DELETE FROM messages WHERE expires_at IS NOT NULL AND expires_at <= ?", time.Now().Unix())
		}
	}()

	// Start Telegram bot polling and notify startup
	monitoring.StartBotPolling()
	monitoring.NotifyStartup()
	monitoring.TestSentry()

	// Initialize Echo instance
	e := echo.New()

	// Custom error handler — sends 5xx to Telegram
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		e.DefaultHTTPErrorHandler(err, c)
		if he, ok := err.(*echo.HTTPError); ok {
			if he.Code >= 500 {
				msg := fmt.Sprintf("%s %s → %d: %v", c.Request().Method, c.Request().URL.Path, he.Code, err)
				monitoring.SendTelegramError(msg)
			}
		}
	}

	// Global Middleware
	e.Use(echomiddleware.Logger())
	e.Use(echomiddleware.Recover())
	e.Use(middleware.SecurityHeaders)
	e.Use(sentryecho.New(sentryecho.Options{Repanic: true}))

	// Global IP rate limiter: 100 requests/min per IP
	globalRateLimiter := middleware.NewIPRateLimiter(rate.Limit(100.0/60.0), 100)
	e.Use(globalRateLimiter.Middleware())

	// Configure CORS
	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:3000,http://localhost:8080" // Default for development
	}
	e.Use(echomiddleware.CORSWithConfig(echomiddleware.CORSConfig{
		AllowOrigins: strings.Split(allowedOrigins, ","),
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Rate Limiter for Auth Routes (5 requests per minute per IP)
	authRateLimiter := middleware.NewRateLimiter(rate.Limit(5.0/60.0), 5)

	// Public Routes (no auth required)
	e.POST("/register", handlers.Register, authRateLimiter.Middleware())

	// Passwordless auth
	e.POST("/auth/challenge", handlers.CreateChallenge, authRateLimiter.Middleware())
	e.POST("/auth/verify", handlers.VerifyChallenge, authRateLimiter.Middleware())
	e.POST("/auth/qr/create", handlers.CreateQRSession)
	e.GET("/auth/qr/status/:id", handlers.PollQRSession)
	e.GET("/auth/backup/:username", handlers.GetKeyBackup, authRateLimiter.Middleware())
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Paprika Messenger Backend is Running")
	})
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Bot Webhooks (public but should validate token in handler)
	e.POST("/bot/:token/webhook", handlers.BotWebhook)

	// Public media endpoint
	e.GET("/media/:filename", handlers.GetMedia)

	// Protected Routes (require authentication)
	protected := e.Group("")
	protected.Use(middleware.RequireAuth)

	// WebSocket
	e.GET("/ws", handlers.WebSocketHandler) // Uses query param token

	// Bot API
	protected.POST("/bots/create", handlers.CreateBot)

	// Media API
	protected.POST("/media/upload", handlers.UploadMedia)
	protected.GET("/media/check", handlers.CheckS3Handler)

	// Stories API
	protected.POST("/stories", handlers.CreateStory)
	protected.GET("/stories", handlers.GetStories)

	// User API
	protected.GET("/users/search", handlers.SearchUsers)
	// Contacts API
	protected.GET("/contacts", handlers.GetContacts)
	protected.POST("/contacts", handlers.AddContact)
	protected.DELETE("/contacts/:id", handlers.DeleteContact)
	protected.GET("/users/:id", handlers.GetUserProfile)
	protected.GET("/me", handlers.GetMyProfile)
	protected.POST("/me/profile", handlers.UpdateProfile)
	protected.POST("/me/avatar", handlers.UploadAvatar)

	// FCM API
	protected.POST("/fcm/register", handlers.RegisterFCMToken)
	protected.POST("/fcm/unregister", handlers.UnregisterFCMToken)

	// Chat API (Groups/Channels)
	protected.POST("/chats", handlers.CreateChat)
	protected.GET("/chats", handlers.GetChats)
	protected.GET("/chats/:id", handlers.GetChat)
	protected.POST("/chats/:id/members", handlers.AddChatMember)
	protected.GET("/chats/:id/members", handlers.GetChatMembers)
	protected.DELETE("/chats/:id/members/:userId", handlers.RemoveChatMember)
	protected.POST("/chats/:id/members/:userId/promote", handlers.PromoteChatMember)
	protected.POST("/chats/:id/members/:userId/demote", handlers.DemoteChatMember)
	protected.POST("/chats/:id/leave", handlers.LeaveChat)
	protected.PUT("/chats/:id", handlers.UpdateChat)
	protected.DELETE("/chats/:id", handlers.DeleteChat)
	protected.POST("/chats/:id/read", handlers.MarkChatRead)
	protected.POST("/chats/:id/pin", handlers.PinMessage)
	protected.DELETE("/chats/:id/pin", handlers.UnpinMessage)
	protected.GET("/chats/:id/pinned", handlers.GetPinnedMessage)
	protected.POST("/chats/:id/invite", handlers.GenerateInviteLink)
	protected.DELETE("/chats/:id/invite", handlers.RevokeInviteLink)

	// Invite join (public)
	e.GET("/invite/:token", handlers.GetChatByInvite)
	protected.POST("/invite/:token/join", handlers.JoinByInvite)

	// Reactions
	protected.POST("/messages/:id/reactions", handlers.AddReaction)
	protected.DELETE("/messages/:id/reactions/:emoji", handlers.RemoveReaction)
	protected.GET("/messages/:id/reactions", handlers.GetReactions)
	protected.POST("/chats/:id/messages", handlers.SendMessage)
	protected.GET("/chats/:id/messages", handlers.GetChatMessages)

	// TURN credentials for WebRTC
	protected.GET("/turn-credentials", handlers.GetTurnCredentials)

	// Call API (Voice/Video Calls)
	protected.POST("/calls", handlers.InitiateCall)
	protected.GET("/calls/history", handlers.GetCallHistory)
	protected.POST("/calls/:id/accept", handlers.AcceptCall)
	protected.POST("/calls/:id/reject", handlers.RejectCall)
	protected.POST("/calls/:id/end", handlers.EndCall)

	// Message Actions (Edit/Delete/Forward)
	protected.PUT("/messages/:id", handlers.EditMessage)
	protected.DELETE("/messages/:id", handlers.DeleteMessage)
	protected.POST("/messages/:id/forward", handlers.ForwardMessage)

	// Passwordless auth (protected)
	protected.POST("/auth/qr/confirm", handlers.ConfirmQRSession)
	protected.POST("/auth/backup", handlers.SaveKeyBackup)

	// Sessions
	protected.GET("/sessions", handlers.GetSessions)
	protected.DELETE("/sessions/:id", handlers.DeleteSession)

	// Polls
	protected.GET("/polls/:id", handlers.GetPoll)
	protected.POST("/polls/:id/vote", handlers.VotePoll)

	// Chat preferences
	protected.POST("/chats/:id/mute", handlers.MuteChat)
	protected.POST("/chats/:id/archive", handlers.ArchiveChat)
	protected.POST("/chats/:id/pin_chat", handlers.PinChat)

	// Stickers API
	protected.GET("/stickers/packs", handlers.GetStickerPacks)
	protected.POST("/stickers/packs", handlers.CreateStickerPack)
	protected.POST("/stickers", handlers.AddSticker)
	
	// User Media Uploads (Stickers & GIFs)
	protected.POST("/user/stickers/pack", handlers.CreateStickerPackByUser)
	protected.POST("/user/stickers/upload", handlers.UploadSticker)
	protected.POST("/user/gifs/upload", handlers.UploadGif)
	protected.POST("/user/voice/upload", handlers.UploadVoiceMessage)
	protected.POST("/user/video_circle/upload", handlers.UploadVideoCircle)

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-quit
		logger.Log.Info("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := e.Shutdown(ctx); err != nil {
			logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
		}
	}()

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "4242"
	}
	logger.Log.Info("Starting Paprika Messenger Backend",
		zap.String("port", port),
		zap.String("environment", os.Getenv("ENVIRONMENT")))
	
	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		logger.Log.Fatal("Server startup failed", zap.Error(err))
	}
	logger.Log.Info("Server exited gracefully")
}
