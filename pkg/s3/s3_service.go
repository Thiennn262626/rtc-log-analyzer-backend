package s3

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Config struct {
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3UseSSL    bool
}

type s3Service struct {
	client *minio.Client
}

func NewS3Service(cfg Config) (S3Service, error) {

	client, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Secure: cfg.S3UseSSL,
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
	})

	if err != nil {
		return nil, fmt.Errorf("không tạo được MinIO client: %w", err)
	}

	return &s3Service{client: client}, nil
}

func (s *s3Service) GetObjectStream(ctx context.Context, bucket string, objectName string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, bucket, objectName, minio.GetObjectOptions{})

	if err != nil {
		return nil, fmt.Errorf("không lấy được object %s: %w", objectName, err)
	}

	if _, err := obj.Stat(); err != nil {
		return nil, fmt.Errorf("không đọc được thông tin object %s: %w", objectName, err)
	}

	return obj, nil
}

func (s *s3Service) ListObjects(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error) {
	opts := minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}

	var objects []ObjectInfo
	for obj := range s.client.ListObjects(ctx, bucket, opts) {
		if obj.Err != nil {
			return nil, fmt.Errorf("không thể liệt kê object trong bucket %s: %w", bucket, obj.Err)
		}
		objects = append(objects, ObjectInfo{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
		})
	}
	return objects, nil
}

func (s *s3Service) CheckBucketExists(ctx context.Context, bucket string) (bool, error) {
	if isExists, err := s.client.BucketExists(ctx, bucket); err != nil {
		return false, fmt.Errorf("không kiểm tra được bucket: %w", err)
	} else if !isExists {
		return false, nil
	}

	return true, nil
}

func (s *s3Service) MakeBucket(ctx context.Context, bucket string) error {

	err := s.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})

	if err != nil {
		return fmt.Errorf("không tạo được bucket %s: %w", bucket, err)
	}

	return nil
}
