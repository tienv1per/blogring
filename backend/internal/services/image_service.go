package services

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/blogring/backend/internal/config"
)

type ImageService struct {
	client   *minio.Client
	bucket   string
	endpoint string
	useSSL   bool
}

func NewImageService(cfg *config.MinIOConfig) (*ImageService, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, err
	}

	svc := &ImageService{
		client:   client,
		bucket:   cfg.Bucket,
		endpoint: cfg.Endpoint,
		useSSL:   cfg.UseSSL,
	}

	return svc, nil
}

func (s *ImageService) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return err
	}
	if !exists {
		if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{}); err != nil {
			return err
		}

		// Set bucket policy to public read
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}]
		}`, s.bucket)

		if err := s.client.SetBucketPolicy(ctx, s.bucket, policy); err != nil {
			return err
		}
	}
	return nil
}

func (s *ImageService) Upload(ctx context.Context, reader io.Reader, filename string, contentType string, size int64) (string, error) {
	ext := filepath.Ext(filename)
	objectName := fmt.Sprintf("images/%s%s", uuid.New().String(), ext)

	_, err := s.client.PutObject(ctx, s.bucket, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}

	scheme := "http"
	if s.useSSL {
		scheme = "https"
	}
	url := fmt.Sprintf("%s://%s/%s/%s", scheme, s.endpoint, s.bucket, objectName)

	return url, nil
}

func (s *ImageService) Delete(ctx context.Context, objectURL string) error {
	// Extract object name from URL
	prefix := fmt.Sprintf("%s/", s.bucket)
	idx := strings.Index(objectURL, prefix)
	if idx == -1 {
		return fmt.Errorf("invalid object URL")
	}
	objectName := objectURL[idx+len(prefix):]

	return s.client.RemoveObject(ctx, s.bucket, objectName, minio.RemoveObjectOptions{})
}

var AllowedImageTypes = map[string]bool{
	"image/jpeg":    true,
	"image/png":     true,
	"image/gif":     true,
	"image/webp":    true,
	"image/svg+xml": true,
}

const MaxImageSize = 10 * 1024 * 1024 // 10MB

func ValidateImageType(contentType string) bool {
	return AllowedImageTypes[contentType]
}

func ValidateImageSize(size int64) bool {
	return size > 0 && size <= MaxImageSize
}
