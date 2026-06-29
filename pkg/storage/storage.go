package storage

import (
	"context"
	"fmt"
	"io"
)

type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) (url string, err error)
	Delete(ctx context.Context, key string) error
	URL(key string) string
}

type Config struct {
	Provider string
	Local    LocalConfig
	S3       S3Config
}

type LocalConfig struct {
	BasePath string
	BaseURL  string
}

type S3Config struct {
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	BaseURL   string
}

func New(cfg Config) (Storage, error) {
	switch cfg.Provider {
	case "s3":
		return newS3Storage(cfg.S3)
	case "local", "":
		return newLocalStorage(cfg.Local)
	default:
		return nil, fmt.Errorf("unknown storage provider: %s", cfg.Provider)
	}
}
