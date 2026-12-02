package repo

import (
	"context"
	"errors"
	"fmt"
	"time"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/entity"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// AnalysisLogRepo quản lý metadata và tổng hợp phiên phân tích trong MongoDB.
type AnalysisLogRepo interface {
	EnsureIndexes(ctx context.Context) error
	FindBySourceKey(ctx context.Context, sourceKey string) (*entity.AnalysisLogEntity, error)
	UpsertProcessing(ctx context.Context, doc entity.AnalysisLogEntity) error
	MarkCompleted(ctx context.Context, sourceKey string, summary model.SessionSummary) error
	MarkFailed(ctx context.Context, sourceKey, errMsg string) error
	ListRecent(ctx context.Context, limit int64) ([]entity.AnalysisLogEntity, error)
}

type mongoAnalysisLogRepo struct {
	coll *mongo.Collection
}

// NewMongoAnalysisLogRepo khởi tạo repository thao tác với collection analysis_logs.
func NewMongoAnalysisLogRepo(db *mongo.Database) AnalysisLogRepo {
	return &mongoAnalysisLogRepo{
		coll: db.Collection("analysis_logs"),
	}
}

func (r *mongoAnalysisLogRepo) EnsureIndexes(ctx context.Context) error {
	if r.coll == nil {
		return fmt.Errorf("MongoDB chưa được kết nối")
	}
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "sourceKey", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "analyzedAt", Value: -1}},
		},
	}
	if _, err := r.coll.Indexes().CreateMany(ctx, models); err != nil {
		return fmt.Errorf("tạo index analysis_logs thất bại: %w", err)
	}
	return nil
}

func (r *mongoAnalysisLogRepo) FindBySourceKey(ctx context.Context, sourceKey string) (*entity.AnalysisLogEntity, error) {
	if r.coll == nil {
		return nil, fmt.Errorf("MongoDB chưa được kết nối")
	}
	var doc entity.AnalysisLogEntity
	err := r.coll.FindOne(ctx, bson.M{"sourceKey": sourceKey}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("lỗi truy vấn analysis_logs: %w", err)
	}
	return &doc, nil
}

func (r *mongoAnalysisLogRepo) UpsertProcessing(ctx context.Context, doc entity.AnalysisLogEntity) error {
	if r.coll == nil {
		return fmt.Errorf("MongoDB chưa được kết nối")
	}
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"bucket":    doc.Bucket,
			"objectKey": doc.ObjectKey,
			"meetingId": doc.MeetingID,
			"userId":    doc.UserID,
			"status":    entity.AnalysisStatusProcessing,
			"errorMsg":  "",
			"updatedAt": now,
		},
		"$setOnInsert": bson.M{
			"sourceKey": doc.SourceKey,
			"createdAt": now,
		},
	}
	opts := options.UpdateOne().SetUpsert(true)
	if _, err := r.coll.UpdateOne(ctx, bson.M{"sourceKey": doc.SourceKey}, update, opts); err != nil {
		return fmt.Errorf("lỗi lưu trạng thái processing: %w", err)
	}
	return nil
}

func (r *mongoAnalysisLogRepo) MarkCompleted(ctx context.Context, sourceKey string, summary model.SessionSummary) error {
	if r.coll == nil {
		return fmt.Errorf("MongoDB chưa được kết nối")
	}
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"status":     entity.AnalysisStatusCompleted,
			"errorMsg":   "",
			"summary":    summary,
			"analyzedAt": now,
			"updatedAt":  now,
		},
	}
	if _, err := r.coll.UpdateOne(ctx, bson.M{"sourceKey": sourceKey}, update); err != nil {
		return fmt.Errorf("lỗi cập nhật trạng thái completed: %w", err)
	}
	return nil
}

func (r *mongoAnalysisLogRepo) MarkFailed(ctx context.Context, sourceKey, errMsg string) error {
	if r.coll == nil {
		return fmt.Errorf("MongoDB chưa được kết nối")
	}
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"status":    entity.AnalysisStatusFailed,
			"errorMsg":  errMsg,
			"updatedAt": now,
		},
	}
	if _, err := r.coll.UpdateOne(ctx, bson.M{"sourceKey": sourceKey}, update); err != nil {
		return fmt.Errorf("lỗi cập nhật trạng thái failed: %w", err)
	}
	return nil
}

func (r *mongoAnalysisLogRepo) ListRecent(ctx context.Context, limit int64) ([]entity.AnalysisLogEntity, error) {
	if r.coll == nil {
		return nil, fmt.Errorf("MongoDB chưa được kết nối")
	}
	if limit <= 0 {
		limit = 50
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "updatedAt", Value: -1}}).
		SetLimit(limit)

	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("lỗi lấy danh sách lịch sử phân tích: %w", err)
	}
	defer cursor.Close(ctx)

	var results []entity.AnalysisLogEntity
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("lỗi đọc danh sách lịch sử phân tích: %w", err)
	}
	return results, nil
}
