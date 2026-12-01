package service

import (
	"context"
	"fmt"
	"io"
	"strings"
	"webrtc-log-analyzer/internal/core/analyzer"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/dto"
	"webrtc-log-analyzer/pkg/s3"
)

type AnalyzerService interface {
	ListLogs(ctx context.Context, bucket, prefix string) (*dto.ListLogsResponse, error)
	AnalyzeS3(ctx context.Context, req dto.AnalyzeS3Request) (*model.AnalyzeResult, error)
	AnalyzeReader(ctx context.Context, r io.Reader, source, groupBy string) (*model.AnalyzeResult, error)
}

type analyzerService struct {
	s3Client      s3.S3Service
	defaultBucket string
	pipeline      *analyzer.Pipeline
}

func NewAnalyzerService(s3Client s3.S3Service, defaultBucket string) AnalyzerService {
	return &analyzerService{
		s3Client:      s3Client,
		defaultBucket: defaultBucket,
		pipeline:      analyzer.NewPipeline(),
	}
}

func (s *analyzerService) ListLogs(ctx context.Context, bucket, prefix string) (*dto.ListLogsResponse, error) {
	if s.s3Client == nil {
		return nil, fmt.Errorf("s3 client is not configured")
	}

	targetBucket := strings.TrimSpace(bucket)
	if targetBucket == "" {
		targetBucket = s.defaultBucket
	}
	if targetBucket == "" {
		return nil, fmt.Errorf("bucket name is required")
	}

	exists, err := s.s3Client.CheckBucketExists(ctx, targetBucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket %s: %w", targetBucket, err)
	}
	if !exists {
		return nil, fmt.Errorf("bucket %q does not exist", targetBucket)
	}

	objects, err := s.s3Client.ListObjects(ctx, targetBucket, strings.TrimSpace(prefix))
	if err != nil {
		return nil, err
	}

	return &dto.ListLogsResponse{
		Bucket:  targetBucket,
		Prefix:  strings.TrimSpace(prefix),
		Count:   len(objects),
		Objects: objects,
	}, nil
}

func (s *analyzerService) AnalyzeS3(ctx context.Context, req dto.AnalyzeS3Request) (*model.AnalyzeResult, error) {
	targetBucket := strings.TrimSpace(req.Bucket)
	if targetBucket == "" {
		targetBucket = s.defaultBucket
	}
	return s.pipeline.AnalyzeS3Object(ctx, s.s3Client, targetBucket, strings.TrimSpace(req.ObjectKey), strings.TrimSpace(req.GroupBy))
}

func (s *analyzerService) AnalyzeReader(ctx context.Context, r io.Reader, source, groupBy string) (*model.AnalyzeResult, error) {
	return s.pipeline.AnalyzeReader(ctx, r, source, strings.TrimSpace(groupBy))
}
