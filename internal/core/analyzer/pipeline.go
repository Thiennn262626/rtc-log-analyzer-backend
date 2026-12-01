package analyzer

import (
	"context"
	"fmt"
	"io"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/pkg/s3"
)

const (
	GroupByTopPCID = "top_pcid"
	GroupByPCID    = "pcid"
	GroupByRoom    = "room"
)

// Pipeline orchestrates streaming WebRTC stats parsing, minute aggregation, and summary generation.
type Pipeline interface {
	AnalyzeS3Object(ctx context.Context, s3Client s3.S3Service, bucket, objectKey, groupBy string) (*model.AnalyzeResult, error)
	AnalyzeReader(ctx context.Context, r io.Reader, source, groupBy string) (*model.AnalyzeResult, error)
}

type analysisPipeline struct {
	parser StreamParser
}

// NewPipeline creates a Pipeline using the default StreamParser.
func NewPipeline() Pipeline {
	return NewPipelineWithParser(NewStreamParser())
}

// NewPipelineWithParser creates a Pipeline with a custom StreamParser implementation.
func NewPipelineWithParser(parser StreamParser) Pipeline {
	if parser == nil {
		parser = NewStreamParser()
	}
	return &analysisPipeline{parser: parser}
}

func (p *analysisPipeline) AnalyzeS3Object(
	ctx context.Context,
	s3Client s3.S3Service,
	bucket string,
	objectKey string,
	groupBy string,
) (*model.AnalyzeResult, error) {
	if s3Client == nil {
		return nil, fmt.Errorf("s3 client is not configured")
	}
	if bucket == "" {
		return nil, fmt.Errorf("bucket name is required")
	}
	if objectKey == "" {
		return nil, fmt.Errorf("objectKey is required")
	}

	exists, err := s3Client.CheckBucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket %s: %w", bucket, err)
	}
	if !exists {
		return nil, fmt.Errorf("bucket %q does not exist", bucket)
	}

	reader, err := s3Client.GetObjectStream(ctx, bucket, objectKey)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	source := fmt.Sprintf("s3://%s/%s", bucket, objectKey)
	return p.AnalyzeReader(ctx, reader, source, groupBy)
}

func (p *analysisPipeline) AnalyzeReader(
	ctx context.Context,
	r io.Reader,
	source string,
	groupBy string,
) (*model.AnalyzeResult, error) {
	if groupBy == "" {
		groupBy = GroupByTopPCID
	}
	switch groupBy {
	case GroupByTopPCID, GroupByPCID, GroupByRoom:
	default:
		return nil, fmt.Errorf("unsupported groupBy %q (allowed: %s, %s, %s)", groupBy, GroupByTopPCID, GroupByPCID, GroupByRoom)
	}

	agg, err := p.parser.ParseIntoAggregator(ctx, r)
	if err != nil {
		return nil, err
	}

	var timeline []model.MinuteMetric
	var byPCID map[string][]model.MinuteMetric

	switch groupBy {
	case GroupByRoom:
		timeline = agg.BuildRoomMinuteMetrics()
	case GroupByPCID:
		byPCID = agg.BuildMinuteMetricsByPCID()
		timeline = agg.BuildMinuteMetrics()
	default:
		timeline = agg.BuildMinuteMetrics()
	}

	return &model.AnalyzeResult{
		Source:   source,
		GroupBy:  groupBy,
		Summary:  agg.Summarize(timeline),
		Timeline: timeline,
		ByPCID:   byPCID,
	}, nil
}
