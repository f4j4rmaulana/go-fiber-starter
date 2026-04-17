package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go-fiber-starter/config"
)

// Client is the global MinIO client.
var Client *minio.Client

// Connect initialises the MinIO client and ensures the default bucket exists.
func Connect() {
	var err error
	Client, err = minio.New(config.App.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.App.MinioAccessKey, config.App.MinioSecretKey, ""),
		Secure: config.App.MinioUseSSL,
	})
	if err != nil {
		log.Fatalf("[minio] failed to init client: %v", err)
	}

	// Ensure default bucket exists
	ctx := context.Background()
	bucket := config.App.MinioBucket
	exists, err := Client.BucketExists(ctx, bucket)
	if err != nil {
		log.Fatalf("[minio] failed to check bucket: %v", err)
	}
	if !exists {
		if err := Client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			log.Fatalf("[minio] failed to create bucket '%s': %v", bucket, err)
		}
		log.Printf("[minio] bucket '%s' created", bucket)
	}

	log.Printf("[minio] connected to %s, bucket: %s", config.App.MinioEndpoint, bucket)
}

// UploadFile uploads a multipart file to MinIO and returns the object name.
func UploadFile(ctx context.Context, file *multipart.FileHeader, folder string) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	objectName := fmt.Sprintf("%s/%d_%s", folder, time.Now().UnixMilli(), file.Filename)

	_, err = Client.PutObject(ctx, config.App.MinioBucket, objectName, src, file.Size, minio.PutObjectOptions{
		ContentType: file.Header.Get("Content-Type"),
	})
	if err != nil {
		return "", fmt.Errorf("upload to minio: %w", err)
	}

	return objectName, nil
}

// GetPresignedURL returns a temporary pre-signed download URL (default: 1 hour).
func GetPresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	url, err := Client.PresignedGetObject(ctx, config.App.MinioBucket, objectName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("presign url: %w", err)
	}
	return url.String(), nil
}

// DeleteFile removes an object from MinIO.
func DeleteFile(ctx context.Context, objectName string) error {
	return Client.RemoveObject(ctx, config.App.MinioBucket, objectName, minio.RemoveObjectOptions{})
}

// GetObject returns the raw reader for an object (for streaming).
func GetObject(ctx context.Context, objectName string) (io.ReadCloser, *minio.ObjectInfo, error) {
	obj, err := Client.GetObject(ctx, config.App.MinioBucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, nil, err
	}
	info, err := obj.Stat()
	if err != nil {
		return nil, nil, err
	}
	return obj, &info, nil
}
