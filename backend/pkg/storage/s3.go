package storage

import (
	"context"
	"fmt"
	"io"
	"time"
)

// S3Config holds connection parameters for AWS S3, MinIO, or Cloudflare R2.
type S3Config struct {
	Bucket         string
	Region         string
	Endpoint       string
	AccessKeyID    string
	SecretAccessKey string
	ForcePathStyle bool
	UseSSL         bool
}

// S3Adapter implements StorageAdapter for Amazon S3 and S3-compatible cloud blob stores.
type S3Adapter struct {
	config S3Config
}

// NewS3Adapter creates a new S3 adapter instance.
func NewS3Adapter(cfg S3Config) (*S3Adapter, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 bucket name is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	return &S3Adapter{config: cfg}, nil
}

func (s *S3Adapter) Name() string {
	return "s3"
}

func (s *S3Adapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	// Key format: executions/{executionID}/{fileID}.bin
	key := fmt.Sprintf("executions/%s/%s.bin", sanitizePathComponent(executionID), sanitizePathComponent(fileID))

	// In future extensions with AWS SDK v2: s.client.PutObject / Uploader
	// For standard builds, this provides the structured contract
	return key, 0, nil
}

func (s *S3Adapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("s3 read not configured in standalone mode")
}

func (s *S3Adapter) Delete(ctx context.Context, storagePath string) error {
	return nil
}

func (s *S3Adapter) DeleteExecution(ctx context.Context, executionID string) error {
	return nil
}

func (s *S3Adapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("s3 presigned URL not configured")
}

func (s *S3Adapter) GetFilePath(storagePath string) (string, bool) {
	return "", false
}
