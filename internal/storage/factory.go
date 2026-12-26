package storage

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
)

// New initializes the appropriate Storage provider based on configuration.
// In non-production environments, incomplete S3/R2 credentials fall back to LocalStorage.
func New(cfg *config.Config) Storage {
	s, err := NewWithError(cfg)
	if err != nil {
		slog.Warn("Storage initialization warning, falling back to LocalStorage", slog.Any("error", err))
		return NewLocalStorage(cfg.UploadDir)
	}
	return s
}

// NewWithError initializes the Storage provider and returns an error in production
// when S3/R2 is configured with incomplete credentials or fails to initialize.
func NewWithError(cfg *config.Config) (Storage, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.StorageDriver))
	isProd := strings.EqualFold(strings.TrimSpace(cfg.AppEnv), "production")

	if driver == "s3" || driver == "r2" {
		if strings.TrimSpace(cfg.S3Bucket) == "" || strings.TrimSpace(cfg.S3AccessKeyID) == "" || strings.TrimSpace(cfg.S3SecretAccessKey) == "" {
			if isProd {
				return nil, fmt.Errorf("STORAGE_DRIVER is set to '%s' in production but S3_BUCKET / S3_ACCESS_KEY_ID / S3_SECRET_ACCESS_KEY are incomplete", driver)
			}
			slog.Warn("STORAGE_DRIVER is set to 's3'/'r2' but S3_BUCKET / S3_ACCESS_KEY_ID / S3_SECRET_ACCESS_KEY are incomplete. Falling back to LocalStorage.")
			return NewLocalStorage(cfg.UploadDir), nil
		}

		s3Storage, err := NewS3Storage(context.Background(), S3Config{
			DriverName:      driver,
			Bucket:          cfg.S3Bucket,
			Region:          cfg.S3Region,
			Endpoint:        cfg.S3Endpoint,
			AccessKeyID:     cfg.S3AccessKeyID,
			SecretAccessKey: cfg.S3SecretAccessKey,
			PublicURL:       cfg.S3PublicURL,
		})
		if err != nil {
			if isProd {
				return nil, fmt.Errorf("failed to initialize S3/R2 storage in production: %w", err)
			}
			slog.Error("Failed to initialize S3/R2 Storage, falling back to LocalStorage", slog.Any("error", err))
			return NewLocalStorage(cfg.UploadDir), nil
		}

		providerName := "S3 Storage"
		if driver == "r2" || strings.Contains(cfg.S3Endpoint, "r2.cloudflarestorage.com") {
			providerName = "Cloudflare R2 Storage"
		}
		slog.Info("Initializing "+providerName+" (Cloud Mode)", slog.String("bucket", cfg.S3Bucket))
		return s3Storage, nil
	}

	slog.Info("Initializing LocalStorage (Local Mode)", slog.String("dir", cfg.UploadDir))
	return NewLocalStorage(cfg.UploadDir), nil
}
