package s3

import (
	"context"
	"io"
	"time"
)

type ObjectInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"lastModified"`
}

type S3Service interface {
	GetObjectStream(ctx context.Context, bucket string, objectName string) (io.ReadCloser, error)
	ListObjects(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error)
	CheckBucketExists(ctx context.Context, bucket string) (bool, error)
	MakeBucket(ctx context.Context, bucket string) error
}
