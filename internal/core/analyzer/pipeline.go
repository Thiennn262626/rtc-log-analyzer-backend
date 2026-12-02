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
)

// Pipeline điều phối luồng đọc log WebRTC theo nhịp gốc và tổng hợp kết quả.
type Pipeline interface {
	AnalyzeS3Object(ctx context.Context, s3Client s3.S3Service, bucket, objectKey, groupBy string) (*model.AnalyzeResult, error)
	AnalyzeReader(ctx context.Context, r io.Reader, source, groupBy string) (*model.AnalyzeResult, error)
}

type analysisPipeline struct {
	parser StreamParser
}

// NewPipeline khởi tạo Pipeline dùng StreamParser mặc định.
func NewPipeline() Pipeline {
	return &analysisPipeline{
		parser: NewStreamParser(),
	}
}

func (p *analysisPipeline) AnalyzeS3Object(
	ctx context.Context,
	s3Client s3.S3Service,
	bucket string,
	objectKey string,
	groupBy string,
) (*model.AnalyzeResult, error) {
	if s3Client == nil {
		return nil, fmt.Errorf("S3 client chưa được cấu hình")
	}
	if bucket == "" {
		return nil, fmt.Errorf("tên bucket không được để trống")
	}
	if objectKey == "" {
		return nil, fmt.Errorf("objectKey không được để trống")
	}

	exists, err := s3Client.CheckBucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("lỗi kiểm tra bucket %s: %w", bucket, err)
	}
	if !exists {
		return nil, fmt.Errorf("bucket %q không tồn tại", bucket)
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
	if groupBy != GroupByTopPCID && groupBy != GroupByPCID {
		return nil, fmt.Errorf("groupBy %q không hợp lệ (chỉ hỗ trợ: %s, %s)", groupBy, GroupByTopPCID, GroupByPCID)
	}

	analyzer := NewIntervalAnalyzer()
	if err := p.parser.ParseIntoAnalyzer(ctx, r, analyzer); err != nil {
		return nil, err
	}

	primaryPCID := analyzer.PrimaryPCID()
	timeline := analyzer.BuildPrimaryTimeline()

	var byPCID map[string][]model.IntervalMetric
	if groupBy == GroupByPCID {
		byPCID = analyzer.BuildByPCID()
	}

	return &model.AnalyzeResult{
		Source:   source,
		GroupBy:  groupBy,
		Summary:  analyzer.Summarize(timeline, primaryPCID),
		Timeline: timeline,
		ByPCID:   byPCID,
	}, nil
}
