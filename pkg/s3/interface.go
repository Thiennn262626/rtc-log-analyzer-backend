package s3

import (
	"context"
	"io"
)

type S3Service interface {
	GetObjectStream(ctx context.Context, bucket string, objectName string) (io.ReadCloser, error)
	CheckBucketExists(ctx context.Context, bucket string) (bool, error)
	MakeBucket(ctx context.Context, bucket string) error
}
