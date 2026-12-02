package entity

import (
	"time"
	"webrtc-log-analyzer/internal/core/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	AnalysisStatusProcessing = "processing"
	AnalysisStatusCompleted  = "completed"
	AnalysisStatusFailed     = "failed"
)

// AnalysisLogEntity lưu metadata và kết quả tổng hợp của một file log trong MongoDB.
type AnalysisLogEntity struct {
	ID         bson.ObjectID        `bson:"_id,omitempty" json:"id"`
	SourceKey  string               `bson:"sourceKey" json:"sourceKey"`
	Bucket     string               `bson:"bucket" json:"bucket"`
	ObjectKey  string               `bson:"objectKey" json:"objectKey"`
	MeetingID  string               `bson:"meetingId,omitempty" json:"meetingId,omitempty"`
	UserID     string               `bson:"userId,omitempty" json:"userId,omitempty"`
	Status     string               `bson:"status" json:"status"`
	ErrorMsg   string               `bson:"errorMsg,omitempty" json:"errorMsg,omitempty"`
	Summary    model.SessionSummary `bson:"summary" json:"summary"`
	AnalyzedAt time.Time            `bson:"analyzedAt" json:"analyzedAt"`
	CreatedAt  time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time            `bson:"updatedAt" json:"updatedAt"`
}
