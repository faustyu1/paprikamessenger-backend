package fcm

import (
	"context"
	"os"
	"sync"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"go.uber.org/zap"
	"google.golang.org/api/option"
	"paprika-backend/internal/logger"
)

var (
	client *messaging.Client
	once   sync.Once
)

// Initialize Firebase Cloud Messaging
func Init() error {
	var initErr error
	
	once.Do(func() {
		credentialsPath := os.Getenv("FIREBASE_CREDENTIALS_PATH")
		if credentialsPath == "" {
			logger.Log.Warn("FIREBASE_CREDENTIALS_PATH not set, FCM will not be initialized")
			return
		}

		// Check if file exists
		if _, err := os.Stat(credentialsPath); os.IsNotExist(err) {
			logger.Log.Warn("Firebase credentials file not found",
				zap.String("path", credentialsPath))
			return
		}

		ctx := context.Background()
		opt := option.WithCredentialsFile(credentialsPath)
		
		app, err := firebase.NewApp(ctx, nil, opt)
		if err != nil {
			logger.Log.Error("Failed to initialize Firebase app", zap.Error(err))
			initErr = err
			return
		}

		client, err = app.Messaging(ctx)
		if err != nil {
			logger.Log.Error("Failed to initialize Firebase Messaging client", zap.Error(err))
			initErr = err
			return
		}

		logger.Log.Info("Firebase Cloud Messaging initialized successfully")
	})

	return initErr
}

// GetClient returns the FCM client instance
func GetClient() *messaging.Client {
	return client
}

// IsEnabled returns true if FCM is properly initialized
func IsEnabled() bool {
	return client != nil
}

// SendNotification sends a push notification to a specific device
func SendNotification(ctx context.Context, token string, data map[string]string) error {
	if !IsEnabled() {
		logger.Log.Debug("FCM not enabled, skipping notification")
		return nil
	}

	message := &messaging.Message{
		Token: token,
		Data:  data,
		Android: &messaging.AndroidConfig{
			Priority: "high",
		},
	}

	response, err := client.Send(ctx, message)
	if err != nil {
		logger.Log.Error("Failed to send FCM notification",
			zap.Error(err),
			zap.String("token", token))
		return err
	}

	logger.Log.Info("FCM notification sent successfully",
		zap.String("messageId", response))
	return nil
}

// SendMulticast sends a notification to multiple devices
func SendMulticast(ctx context.Context, tokens []string, data map[string]string) (*messaging.BatchResponse, error) {
	if !IsEnabled() {
		logger.Log.Debug("FCM not enabled, skipping multicast")
		return nil, nil
	}

	message := &messaging.MulticastMessage{
		Data:   data,
		Tokens: tokens,
		Android: &messaging.AndroidConfig{
			Priority: "high",
		},
	}

	response, err := client.SendMulticast(ctx, message)
	if err != nil {
		logger.Log.Error("Failed to send FCM multicast",
			zap.Error(err),
			zap.Int("tokenCount", len(tokens)))
		return nil, err
	}

	logger.Log.Info("FCM multicast sent",
		zap.Int("successCount", response.SuccessCount),
		zap.Int("failureCount", response.FailureCount))

	// Log failures
	for idx, resp := range response.Responses {
		if !resp.Success {
			logger.Log.Warn("Failed to send to device",
				zap.Int("index", idx),
				zap.String("error", resp.Error.Error()))
		}
	}

	return response, nil
}

// SendToTopic sends a notification to a topic
func SendToTopic(ctx context.Context, topic string, data map[string]string) error {
	if !IsEnabled() {
		logger.Log.Debug("FCM not enabled, skipping topic notification")
		return nil
	}

	message := &messaging.Message{
		Topic: topic,
		Data:  data,
		Android: &messaging.AndroidConfig{
			Priority: "high",
		},
	}

	response, err := client.Send(ctx, message)
	if err != nil {
		logger.Log.Error("Failed to send FCM topic notification",
			zap.Error(err),
			zap.String("topic", topic))
		return err
	}

	logger.Log.Info("FCM topic notification sent successfully",
		zap.String("messageId", response),
		zap.String("topic", topic))
	return nil
}
