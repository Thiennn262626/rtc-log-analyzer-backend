package dto

import (
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/entity"
	"webrtc-log-analyzer/pkg/s3"
)

type AnalyzeS3Request struct {
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"objectKey"`
	GroupBy   string `json:"groupBy"`
	Force     bool   `json:"force"`
	MeetingID string `json:"meetingId"`
	UserID    string `json:"userId"`
}

type ListLogsResponse struct {
	Bucket  string          `json:"bucket"`
	Prefix  string          `json:"prefix"`
	Count   int             `json:"count"`
	Objects []s3.ObjectInfo `json:"objects"`
}

type HistoryResponse struct {
	Count int                        `json:"count"`
	Items []entity.AnalysisLogEntity `json:"items"`
}

type MetricsQueryResponse struct {
	SourceKey  string                          `json:"sourceKey"`
	Resolution string                          `json:"resolution"`
	Summary    *model.SessionSummary           `json:"summary,omitempty"`
	Timeline   []model.IntervalMetric          `json:"timeline"`
	ByPCID     map[string][]model.IntervalMetric `json:"byPcid,omitempty"`
}
