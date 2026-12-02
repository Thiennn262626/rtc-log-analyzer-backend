package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"webrtc-log-analyzer/internal/core/analyzer"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/dto"
	"webrtc-log-analyzer/internal/entity"
	"webrtc-log-analyzer/internal/repo"
	"webrtc-log-analyzer/pkg/logger"
	"webrtc-log-analyzer/pkg/s3"
)

const (
	ResolutionRaw    = "raw"
	ResolutionMinute = "minute"
	ingestBatchSize  = 2000
)

type AnalyzerService interface {
	ListLogs(ctx context.Context, bucket, prefix string) (*dto.ListLogsResponse, error)
	AnalyzeS3(ctx context.Context, req dto.AnalyzeS3Request) (*model.AnalyzeResult, error)
	ListHistory(ctx context.Context, limit int64) (*dto.HistoryResponse, error)
	QueryMetrics(ctx context.Context, q repo.IntervalQuery, resolution string) (*dto.MetricsQueryResponse, error)
}

type analyzerService struct {
	s3Client      s3.S3Service
	defaultBucket string
	pipeline      analyzer.Pipeline
	analysisRepo  repo.AnalysisLogRepo
	intervalRepo  repo.IntervalMetricRepo
}

// NewAnalyzerService khởi tạo service điều phối đọc S3, phân tích và lưu/truy vấn MongoDB + ClickHouse.
func NewAnalyzerService(
	s3Client s3.S3Service,
	defaultBucket string,
	analysisRepo repo.AnalysisLogRepo,
	intervalRepo repo.IntervalMetricRepo,
) AnalyzerService {
	return &analyzerService{
		s3Client:      s3Client,
		defaultBucket: defaultBucket,
		pipeline:      analyzer.NewPipeline(),
		analysisRepo:  analysisRepo,
		intervalRepo:  intervalRepo,
	}
}

func (s *analyzerService) ListLogs(ctx context.Context, bucket, prefix string) (*dto.ListLogsResponse, error) {
	if s.s3Client == nil {
		return nil, fmt.Errorf("S3 client chưa được cấu hình")
	}

	targetBucket := strings.TrimSpace(bucket)
	if targetBucket == "" {
		targetBucket = s.defaultBucket
	}
	if targetBucket == "" {
		return nil, fmt.Errorf("tên bucket không được để trống")
	}

	exists, err := s.s3Client.CheckBucketExists(ctx, targetBucket)
	if err != nil {
		return nil, fmt.Errorf("lỗi kiểm tra bucket %s: %w", targetBucket, err)
	}
	if !exists {
		return nil, fmt.Errorf("bucket %q không tồn tại", targetBucket)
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
	objectKey := strings.TrimSpace(req.ObjectKey)
	groupBy := strings.TrimSpace(req.GroupBy)
	if groupBy == "" {
		groupBy = analyzer.GroupByTopPCID
	}
	if groupBy != analyzer.GroupByTopPCID && groupBy != analyzer.GroupByPCID {
		return nil, fmt.Errorf("groupBy %q không hợp lệ (chỉ hỗ trợ: %s, %s)", groupBy, analyzer.GroupByTopPCID, analyzer.GroupByPCID)
	}
	if targetBucket == "" {
		return nil, fmt.Errorf("tên bucket không được để trống")
	}
	if objectKey == "" {
		return nil, fmt.Errorf("objectKey không được để trống")
	}

	sourceKey := fmt.Sprintf("s3://%s/%s", targetBucket, objectKey)

	// Nếu file đã phân tích xong trước đó và không yêu cầu force -> đọc thẳng từ MongoDB + ClickHouse.
	var existing *entity.AnalysisLogEntity
	if s.analysisRepo != nil {
		var err error
		existing, err = s.analysisRepo.FindBySourceKey(ctx, sourceKey)
		if err != nil {
			logger.Log.Warn().Err(err).Str("sourceKey", sourceKey).Msg("⚠️ Không đọc được metadata từ MongoDB, tiếp tục phân tích từ S3")
		}
		if !req.Force && existing != nil && existing.Status == entity.AnalysisStatusCompleted && s.intervalRepo != nil {
			cachedRes, err := s.buildResultFromClickHouse(ctx, sourceKey, groupBy, existing.Summary)
			if err == nil && (len(cachedRes.Timeline) > 0 || existing.Summary.TotalIntervals == 0) {
				return cachedRes, nil
			}
		}
	}

	if s.s3Client == nil {
		return nil, fmt.Errorf("S3 client chưa được cấu hình")
	}
	exists, err := s.s3Client.CheckBucketExists(ctx, targetBucket)
	if err != nil {
		return nil, fmt.Errorf("lỗi kiểm tra bucket %s: %w", targetBucket, err)
	}
	if !exists {
		return nil, fmt.Errorf("bucket %q không tồn tại", targetBucket)
	}

	reader, err := s.s3Client.GetObjectStream(ctx, targetBucket, objectKey)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	if s.analysisRepo != nil {
		_ = s.analysisRepo.UpsertProcessing(ctx, entity.AnalysisLogEntity{
			SourceKey: sourceKey,
			Bucket:    targetBucket,
			ObjectKey: objectKey,
			MeetingID: strings.TrimSpace(req.MeetingID),
			UserID:    strings.TrimSpace(req.UserID),
		})
	}

	// Khi chưa có ClickHouse thì chạy phân tích trên RAM như fallback.
	if s.intervalRepo == nil {
		res, err := s.pipeline.AnalyzeReader(ctx, reader, sourceKey, groupBy)
		if err != nil {
			s.markFailedSafe(sourceKey, err)
			return nil, err
		}
		if s.analysisRepo != nil {
			_ = s.analysisRepo.MarkCompleted(ctx, sourceKey, res.Summary)
		}
		return res, nil
	}

	// Xóa dữ liệu cũ của sourceKey nếu đã từng tồn tại để tránh trùng nhịp khi phân tích lại.
	if existing != nil {
		if err := s.intervalRepo.DeleteBySourceKey(ctx, sourceKey); err != nil {
			s.markFailedSafe(sourceKey, err)
			return nil, err
		}
	}

	// Đọc tuần tự từng snapshot và flush theo lô sang ClickHouse (giữ RAM thấp cho file lớn).
	scanner := analyzer.NewSnapshotScanner(reader)
	ia := analyzer.NewIntervalAnalyzer()
	batch := make([]model.IntervalMetric, 0, ingestBatchSize)
	meetingID := strings.TrimSpace(req.MeetingID)
	userID := strings.TrimSpace(req.UserID)

	for scanner.Scan(ctx) {
		metric, ok := ia.ProcessReport(scanner.Report())
		if !ok {
			continue
		}
		batch = append(batch, metric)
		if len(batch) >= ingestBatchSize {
			if err := s.intervalRepo.InsertBatch(ctx, sourceKey, meetingID, userID, batch); err != nil {
				s.markFailedSafe(sourceKey, err)
				return nil, err
			}
			batch = batch[:0]
		}
	}
	if err := scanner.Err(); err != nil {
		s.markFailedSafe(sourceKey, err)
		return nil, err
	}
	if len(batch) > 0 {
		if err := s.intervalRepo.InsertBatch(ctx, sourceKey, meetingID, userID, batch); err != nil {
			s.markFailedSafe(sourceKey, err)
			return nil, err
		}
	}

	primaryPCID := ia.PrimaryPCID()
	summary := ia.BuildSummary(primaryPCID)
	if s.analysisRepo != nil {
		if err := s.analysisRepo.MarkCompleted(ctx, sourceKey, summary); err != nil {
			logger.Log.Warn().Err(err).Str("sourceKey", sourceKey).Msg("⚠️ Lưu trạng thái completed vào MongoDB thất bại")
		}
	}

	return s.buildResultFromClickHouse(ctx, sourceKey, groupBy, summary)
}

func (s *analyzerService) ListHistory(ctx context.Context, limit int64) (*dto.HistoryResponse, error) {
	if s.analysisRepo == nil {
		return nil, fmt.Errorf("MongoDB chưa kết nối")
	}
	items, err := s.analysisRepo.ListRecent(ctx, limit)
	if err != nil {
		return nil, err
	}
	return &dto.HistoryResponse{
		Count: len(items),
		Items: items,
	}, nil
}

func (s *analyzerService) QueryMetrics(ctx context.Context, q repo.IntervalQuery, resolution string) (*dto.MetricsQueryResponse, error) {
	if s.intervalRepo == nil {
		return nil, fmt.Errorf("ClickHouse chưa kết nối")
	}
	q.SourceKey = strings.TrimSpace(q.SourceKey)
	q.PCID = strings.TrimSpace(q.PCID)
	if q.SourceKey == "" {
		return nil, fmt.Errorf("sourceKey không được để trống")
	}

	resMode := strings.TrimSpace(resolution)
	if resMode == "" {
		resMode = ResolutionRaw
	}
	if resMode != ResolutionRaw && resMode != ResolutionMinute {
		return nil, fmt.Errorf("resolution %q không hợp lệ (chỉ hỗ trợ: %s, %s)", resMode, ResolutionRaw, ResolutionMinute)
	}

	var intervals []model.IntervalMetric
	var err error
	if resMode == ResolutionMinute {
		intervals, err = s.intervalRepo.QueryByMinute(ctx, q)
	} else {
		intervals, err = s.intervalRepo.QueryIntervals(ctx, q)
	}
	if err != nil {
		return nil, err
	}

	var summary *model.SessionSummary
	if s.analysisRepo != nil {
		if doc, err := s.analysisRepo.FindBySourceKey(ctx, q.SourceKey); err == nil && doc != nil {
			sumCopy := doc.Summary
			summary = &sumCopy
		}
	}

	byPCID := groupIntervalsByPCID(intervals)
	timeline := intervals
	if q.PCID == "" && summary != nil && summary.PrimaryPCID != "" {
		if primaryItems, ok := byPCID[summary.PrimaryPCID]; ok {
			timeline = primaryItems
		}
	}

	return &dto.MetricsQueryResponse{
		SourceKey:  q.SourceKey,
		Resolution: resMode,
		Summary:    summary,
		Timeline:   timeline,
		ByPCID:     byPCID,
	}, nil
}

func (s *analyzerService) buildResultFromClickHouse(
	ctx context.Context,
	sourceKey string,
	groupBy string,
	summary model.SessionSummary,
) (*model.AnalyzeResult, error) {
	q := repo.IntervalQuery{SourceKey: sourceKey}
	if groupBy == analyzer.GroupByTopPCID && summary.PrimaryPCID != "" {
		q.PCID = summary.PrimaryPCID
	}

	intervals, err := s.intervalRepo.QueryIntervals(ctx, q)
	if err != nil {
		return nil, err
	}

	if groupBy == analyzer.GroupByPCID {
		byPCID := groupIntervalsByPCID(intervals)
		timeline := byPCID[summary.PrimaryPCID]
		if len(timeline) == 0 {
			timeline = intervals
		}
		return &model.AnalyzeResult{
			Source:   sourceKey,
			GroupBy:  groupBy,
			Summary:  summary,
			Timeline: timeline,
			ByPCID:   byPCID,
		}, nil
	}

	return &model.AnalyzeResult{
		Source:   sourceKey,
		GroupBy:  groupBy,
		Summary:  summary,
		Timeline: intervals,
	}, nil
}

func (s *analyzerService) markFailedSafe(sourceKey string, err error) {
	if s.analysisRepo == nil || err == nil {
		return
	}
	failCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = s.analysisRepo.MarkFailed(failCtx, sourceKey, err.Error())
}

func groupIntervalsByPCID(intervals []model.IntervalMetric) map[string][]model.IntervalMetric {
	if len(intervals) == 0 {
		return nil
	}
	byPCID := make(map[string][]model.IntervalMetric)
	for _, m := range intervals {
		byPCID[m.PCID] = append(byPCID[m.PCID], m)
	}
	return byPCID
}
