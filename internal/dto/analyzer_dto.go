package dto

import "webrtc-log-analyzer/pkg/s3"

type AnalyzeS3Request struct {
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"objectKey"`
	GroupBy   string `json:"groupBy"`
}

type ListLogsResponse struct {
	Bucket  string          `json:"bucket"`
	Prefix  string          `json:"prefix"`
	Count   int             `json:"count"`
	Objects []s3.ObjectInfo `json:"objects"`
}
