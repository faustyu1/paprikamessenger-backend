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
		if c.Response().Committed {
			return
		}

		code := http.StatusInternalServerError
		message := "internal server error"
		if he, ok := err.(*echo.HTTPError); ok {
			code = he.Code
			if code < 500 {
				switch msg := he.Message.(type) {
				case string:
					message = msg
				default:
					message = fmt.Sprint(msg)
				}
			}
		}

		_ = c.JSON(code, map[string]interface{}{
			"error":      message,
			"request_id": c.Response().Header().Get(echo.HeaderXRequestID),
		})

		if he, ok := err.(*echo.HTTPError); ok {
			if he.Code >= 500 {
				msg := fmt.Sprintf("%s %s → %d: %v", c.Request().Method, c.Request().URL.Path, he.Code, err)
				monitoring.SendTelegramError(msg)
			}
		}
	}

	// Global Middleware
	e.Use(echomiddleware.RequestID())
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
	publicV1 := e.Group("/api/v1")
	publicV1.POST("/register", handlers.V1Register, authRateLimiter.Middleware())

	// Passwordless auth
	publicV1.POST("/auth/challenge", handlers.V1CreateChallenge, authRateLimiter.Middleware())
	publicV1.POST("/auth/verify", handlers.V1VerifyChallenge, authRateLimiter.Middleware())
	publicV1.POST("/auth/qr/create", handlers.V1CreateQRSession)
	publicV1.GET("/auth/qr/status/:id", handlers.V1PollQRSession)
	publicV1.GET("/auth/backup/:username", handlers.V1GetKeyBackup, authRateLimiter.Middleware())
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Paprika Messenger Backend is Running")
	})
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Bot Webhooks (public but should validate token in handler)
	publicV1.POST("/bot/:token/webhook", handlers.BotWebhook)

	// Public media endpoint
	e.GET("/media/:filename", handlers.GetMedia)
	publicV1.GET("/media/:filename", handlers.GetMedia)

	// Protected Routes (require authentication)
	apiV1 := e.Group("/api/v1")
	apiV1.Use(middleware.RequireAuth)

	// Realtime and sync
	apiV1.GET("/updates/ws", handlers.V1UpdatesWebSocket)
	apiV1.GET("/updates", handlers.V1GetUpdates)
	apiV1.GET("/sync", handlers.V1Sync)

	// Account
	apiV1.GET("/account/me", handlers.V1GetAccountMe)
	apiV1.POST("/account/profile", handlers.UpdateProfile)
	apiV1.POST("/account/avatar", handlers.UploadAvatar)
	apiV1.GET("/account/sessions", handlers.V1GetSessions)
	apiV1.DELETE("/account/sessions/:id", handlers.V1DeleteSession)

	// Discovery / users / contacts
	apiV1.GET("/users/search", handlers.V1SearchUsers)
	apiV1.GET("/users/:id", handlers.GetUserProfile)
	apiV1.GET("/contacts", handlers.V1GetContacts)
	apiV1.POST("/contacts", handlers.V1AddContact)
	apiV1.DELETE("/contacts/:id", handlers.V1DeleteContact)

	// Stories
	apiV1.GET("/stories", handlers.V1GetStories)
	apiV1.POST("/stories", handlers.V1CreateStory)

	// Media / notifications / bots
	apiV1.POST("/media/upload", handlers.V1UploadMedia)
	apiV1.GET("/media/check", handlers.V1CheckS3Handler)
	apiV1.POST("/fcm/register", handlers.RegisterFCMToken)
	apiV1.POST("/fcm/unregister", handlers.UnregisterFCMToken)
	apiV1.POST("/bots/create", handlers.CreateBot)

	// Dialogs
	apiV1.POST("/dialogs", handlers.CreateChat)
	apiV1.GET("/dialogs", handlers.V1ListDialogs)
	apiV1.GET("/dialogs/:id", handlers.V1GetDialog)
	apiV1.PUT("/dialogs/:id", handlers.UpdateChat)
	apiV1.DELETE("/dialogs/:id", handlers.DeleteChat)
	apiV1.POST("/dialogs/:id/read", handlers.MarkChatRead)
	apiV1.POST("/dialogs/:id/archive", handlers.ArchiveChat)
	apiV1.POST("/dialogs/:id/mute", handlers.MuteChat)
	apiV1.POST("/dialogs/:id/pin", handlers.PinChat)
	apiV1.GET("/dialogs/:id/messages", handlers.V1ListDialogMessages)
	apiV1.POST("/dialogs/:id/messages", handlers.V1SendMessage)
	apiV1.GET("/dialogs/:id/members", handlers.GetChatMembers)
	apiV1.POST("/dialogs/:id/members", handlers.AddChatMember)
	apiV1.DELETE("/dialogs/:id/members/:userId", handlers.RemoveChatMember)
	apiV1.POST("/dialogs/:id/members/:userId/promote", handlers.PromoteChatMember)
	apiV1.POST("/dialogs/:id/members/:userId/demote", handlers.DemoteChatMember)
	apiV1.POST("/dialogs/:id/leave", handlers.LeaveChat)
	apiV1.POST("/dialogs/:id/messages/pin", handlers.PinMessage)
	apiV1.DELETE("/dialogs/:id/messages/pin", handlers.UnpinMessage)
	apiV1.GET("/dialogs/:id/messages/pinned", handlers.GetPinnedMessage)
	apiV1.POST("/dialogs/:id/invite", handlers.V1GenerateInviteLink)
	apiV1.DELETE("/dialogs/:id/invite", handlers.V1RevokeInviteLink)

	// Invites
	publicV1.GET("/invites/:token", handlers.V1GetChatByInvite)
	apiV1.POST("/invites/:token/join", handlers.V1JoinByInvite)

	// Messages
	apiV1.PUT("/messages/:id", handlers.EditMessage)
	apiV1.DELETE("/messages/:id", handlers.DeleteMessage)
	apiV1.POST("/messages/:id/forward", handlers.ForwardMessage)
	apiV1.POST("/messages/:id/reactions", handlers.V1AddReaction)
	apiV1.DELETE("/messages/:id/reactions/:emoji", handlers.V1RemoveReaction)
	apiV1.GET("/messages/:id/reactions", handlers.V1GetReactions)

	// Calls / rtc
	apiV1.GET("/calls/turn-credentials", handlers.V1GetTurnCredentials)
	apiV1.POST("/calls", handlers.V1InitiateCall)
	apiV1.GET("/calls/history", handlers.V1GetCallHistory)
	apiV1.POST("/calls/:id/accept", handlers.V1AcceptCall)
	apiV1.POST("/calls/:id/reject", handlers.V1RejectCall)
	apiV1.POST("/calls/:id/end", handlers.V1EndCall)

	// Passwordless auth (protected)
	apiV1.POST("/auth/qr/confirm", handlers.V1ConfirmQRSession)
	apiV1.POST("/auth/backup", handlers.V1SaveKeyBackup)

	// Polls / stickers
	apiV1.GET("/polls/:id", handlers.V1GetPoll)
	apiV1.POST("/polls/:id/vote", handlers.V1VotePoll)
	apiV1.GET("/stickers/packs", handlers.GetStickerPacks)
	apiV1.POST("/stickers/packs", handlers.CreateStickerPack)
	apiV1.POST("/stickers", handlers.AddSticker)

	// User Media Uploads (Stickers & GIFs)
	apiV1.POST("/user/stickers/pack", handlers.CreateStickerPackByUser)
	apiV1.POST("/user/stickers/upload", handlers.UploadSticker)
	apiV1.POST("/user/gifs/upload", handlers.UploadGif)
	apiV1.POST("/user/voice/upload", handlers.UploadVoiceMessage)
	apiV1.POST("/user/video_circle/upload", handlers.UploadVideoCircle)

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
