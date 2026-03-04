package media

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var minioClient *minio.Client
var BucketName string

func Init() {
	endpoint := os.Getenv("S3_ENDPOINT_URL")
	accessKeyID := os.Getenv("S3_ACCESS_KEY")
	secretAccessKey := os.Getenv("S3_SECRET_KEY")
	BucketName = os.Getenv("S3_BUCKET")

	// Fallback or skip if not configured? 
	// For now, let's log fatal or print error if critical, but maybe user hasn't set it yet.
	if endpoint == "" {
		fmt.Println("Warning: S3_ENDPOINT_URL not set. Media upload will fail.")
		return
	}

	useSSL := true

	// Initialize minio client object.
	var err error
	minioClient, err = minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("Error initializing MinIO client: %v", err)
	}
}

// SaveFile uploads the file to S3 and returns the filename
func SaveFile(file *multipart.FileHeader) (string, error) {
	if minioClient == nil {
		return "", fmt.Errorf("S3 client not initialized")
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Generate unique object name
	ext := filepath.Ext(file.Filename)
	objectName := fmt.Sprintf("%d_%s%s", time.Now().Unix(), uuid.New().String(), ext)
	
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	ctx := context.Background()

	// Upload the file with FPutObject
	_, err = minioClient.PutObject(ctx, BucketName, objectName, src, file.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	
	if err != nil {
		return "", err
	}

	return objectName, nil
}

// GetPresignedURL generates a temporary signed URL for the object
func GetPresignedURL(objectName string) (string, error) {
	if minioClient == nil {
		return "", fmt.Errorf("S3 client not initialized")
	}

	ctx := context.Background()
	reqParams := make(map[string][]string)

	// Presigned get object URL. 
	presignedURL, err := minioClient.PresignedGetObject(ctx, BucketName, objectName, time.Hour*1, reqParams)
	if err != nil {
		return "", err
	}
	
	return presignedURL.String(), nil
}

// CheckConnection checks if S3 is reachable and bucket exists
func CheckConnection() error {
	if minioClient == nil {
		return fmt.Errorf("S3 client not initialized")
	}
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, BucketName)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("bucket %s does not exist", BucketName)
	}
	return nil
}
