package repo

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/entity"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// IntervalQuery chứa điều kiện lọc khi truy vấn dữ liệu nhịp đo từ ClickHouse.
type IntervalQuery struct {
	SourceKey string
	PCID      string
	From      *time.Time
	To        *time.Time
	Limit     int
}

// IntervalMetricRepo quản lý lưu trữ và truy vấn time-series trong ClickHouse.
type IntervalMetricRepo interface {
	EnsureSchema(ctx context.Context) error
	DeleteBySourceKey(ctx context.Context, sourceKey string) error
	InsertBatch(ctx context.Context, sourceKey, meetingID, userID string, intervals []model.IntervalMetric) error
	QueryIntervals(ctx context.Context, q IntervalQuery) ([]model.IntervalMetric, error)
	QueryByMinute(ctx context.Context, q IntervalQuery) ([]model.IntervalMetric, error)
}

type clickhouseIntervalRepo struct {
	conn driver.Conn
}

// NewClickHouseIntervalRepo khởi tạo repository thao tác với bảng interval_metrics trong ClickHouse.
func NewClickHouseIntervalRepo(conn driver.Conn) IntervalMetricRepo {
	return &clickhouseIntervalRepo{conn: conn}
}

func (r *clickhouseIntervalRepo) EnsureSchema(ctx context.Context) error {
	if r.conn == nil {
		return fmt.Errorf("ClickHouse chưa kết nối")
	}

	ddl := `
CREATE TABLE IF NOT EXISTS interval_metrics (
	source_key                         String,
	meeting_id                         LowCardinality(String),
	user_id                            LowCardinality(String),
	pcid                               String,
	prev_timestamp                     DateTime64(3, 'UTC'),
	timestamp                          DateTime64(3, 'UTC'),
	duration_sec                       Float64,

	delta_packets_sent                 Int64,
	delta_packets_received             Int64,
	delta_packets_lost                 Int64,
	delta_bytes_sent                   Int64,
	delta_bytes_received               Int64,
	jitter_ms                          Float64,
	delta_jitter_buffer_delay          Float64,
	delta_jitter_buffer_emitted_count  Int64,
	delta_concealed_samples            Int64,
	delta_silent_concealed_samples     Int64,
	delta_concealment_events           Int64,
	delta_total_samples_received       Int64,
	inbound_audio_level                Float64,
	outbound_audio_level               Float64,
	audio_level                        Float64,
	inbound_delta_audio_energy         Float64,
	outbound_delta_audio_energy        Float64,
	audio_rtt_ms                       Float64,
	delta_remote_packets_lost          Int64,
	remote_jitter_ms                   Float64,

	packet_loss_rate_pct               Float64,
	inbound_packet_rate                Float64,
	outbound_packet_rate               Float64,
	inbound_bitrate_kbps               Float64,
	outbound_bitrate_kbps              Float64,
	jitter_buffer_delay_ms             Float64,
	active_concealed_samples           Int64,
	active_concealment_rate_pct        Float64,
	inbound_avg_audio_energy           Float64,
	outbound_avg_audio_energy          Float64,

	created_at                         DateTime64(3, 'UTC')
)
ENGINE = ReplacingMergeTree(created_at)
PARTITION BY toYYYYMM(timestamp)
ORDER BY (source_key, pcid, timestamp)
`
	if err := r.conn.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("tạo bảng interval_metrics thất bại: %w", err)
	}
	return nil
}

func (r *clickhouseIntervalRepo) DeleteBySourceKey(ctx context.Context, sourceKey string) error {
	if r.conn == nil {
		return fmt.Errorf("ClickHouse chưa kết nối")
	}
	if err := r.conn.Exec(ctx, `ALTER TABLE interval_metrics DELETE WHERE source_key = ? SETTINGS mutations_sync = 1`, sourceKey); err != nil {
		return fmt.Errorf("xóa dữ liệu cũ trong ClickHouse thất bại: %w", err)
	}
	return nil
}

func (r *clickhouseIntervalRepo) InsertBatch(ctx context.Context, sourceKey, meetingID, userID string, intervals []model.IntervalMetric) error {
	if r.conn == nil {
		return fmt.Errorf("ClickHouse chưa kết nối")
	}
	if len(intervals) == 0 {
		return nil
	}

	batch, err := r.conn.PrepareBatch(ctx, "INSERT INTO interval_metrics")
	if err != nil {
		return fmt.Errorf("chuẩn bị batch insert ClickHouse thất bại: %w", err)
	}

	now := time.Now().UTC()
	for _, m := range intervals {
		row := entity.IntervalMetricRow{
			SourceKey:                     sourceKey,
			MeetingID:                     meetingID,
			UserID:                        userID,
			PCID:                          m.PCID,
			PrevTimestamp:                 m.PrevTimestamp.UTC(),
			Timestamp:                     m.Timestamp.UTC(),
			DurationSec:                   m.DurationSec,
			DeltaPacketsSent:              m.DeltaPacketsSent,
			DeltaPacketsReceived:          m.DeltaPacketsReceived,
			DeltaPacketsLost:              m.DeltaPacketsLost,
			DeltaBytesSent:                m.DeltaBytesSent,
			DeltaBytesReceived:            m.DeltaBytesReceived,
			JitterMs:                      m.JitterMs,
			DeltaJitterBufferDelay:        m.DeltaJitterBufferDelay,
			DeltaJitterBufferEmittedCount: m.DeltaJitterBufferEmittedCount,
			DeltaConcealedSamples:         m.DeltaConcealedSamples,
			DeltaSilentConcealedSamples:   m.DeltaSilentConcealedSamples,
			DeltaConcealmentEvents:        m.DeltaConcealmentEvents,
			DeltaTotalSamplesReceived:     m.DeltaTotalSamplesReceived,
			InboundAudioLevel:             m.InboundAudioLevel,
			OutboundAudioLevel:            m.OutboundAudioLevel,
			AudioLevel:                    m.AudioLevel,
			InboundDeltaAudioEnergy:       m.InboundDeltaAudioEnergy,
			OutboundDeltaAudioEnergy:      m.OutboundDeltaAudioEnergy,
			AudioRTTMs:                    m.AudioRTTMs,
			DeltaRemotePacketsLost:        m.DeltaRemotePacketsLost,
			RemoteJitterMs:                m.RemoteJitterMs,
			PacketLossRatePct:             m.PacketLossRatePct,
			InboundPacketRate:             m.InboundPacketRate,
			OutboundPacketRate:            m.OutboundPacketRate,
			InboundBitrateKbps:            m.InboundBitrateKbps,
			OutboundBitrateKbps:           m.OutboundBitrateKbps,
			JitterBufferDelayMs:           m.JitterBufferDelayMs,
			ActiveConcealedSamples:        m.ActiveConcealedSamples,
			ActiveConcealmentRatePct:      m.ActiveConcealmentRatePct,
			InboundAvgAudioEnergy:         m.InboundAvgAudioEnergy,
			OutboundAvgAudioEnergy:        m.OutboundAvgAudioEnergy,
			CreatedAt:                     now,
		}
		if err := batch.AppendStruct(&row); err != nil {
			return fmt.Errorf("thêm dòng vào batch ClickHouse thất bại: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("gửi batch lên ClickHouse thất bại: %w", err)
	}
	return nil
}

func (r *clickhouseIntervalRepo) QueryIntervals(ctx context.Context, q IntervalQuery) ([]model.IntervalMetric, error) {
	if r.conn == nil {
		return nil, fmt.Errorf("ClickHouse chưa kết nối")
	}

	whereClause, args := buildWhereClause(q)
	query := fmt.Sprintf(`
SELECT
	source_key, meeting_id, user_id, pcid,
	prev_timestamp, timestamp, duration_sec,
	delta_packets_sent, delta_packets_received, delta_packets_lost,
	delta_bytes_sent, delta_bytes_received, jitter_ms,
	delta_jitter_buffer_delay, delta_jitter_buffer_emitted_count,
	delta_concealed_samples, delta_silent_concealed_samples,
	delta_concealment_events, delta_total_samples_received,
	inbound_audio_level, outbound_audio_level, audio_level,
	inbound_delta_audio_energy, outbound_delta_audio_energy,
	audio_rtt_ms, delta_remote_packets_lost, remote_jitter_ms,
	packet_loss_rate_pct, inbound_packet_rate, outbound_packet_rate,
	inbound_bitrate_kbps, outbound_bitrate_kbps, jitter_buffer_delay_ms,
	active_concealed_samples, active_concealment_rate_pct,
	inbound_avg_audio_energy, outbound_avg_audio_energy,
	created_at
FROM interval_metrics FINAL
WHERE %s
ORDER BY pcid ASC, timestamp ASC`, whereClause)

	if q.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", q.Limit)
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("truy vấn ClickHouse thất bại: %w", err)
	}
	defer rows.Close()

	var result []model.IntervalMetric
	for rows.Next() {
		var row entity.IntervalMetricRow
		if err := rows.ScanStruct(&row); err != nil {
			return nil, fmt.Errorf("đọc dòng từ ClickHouse thất bại: %w", err)
		}
		result = append(result, rowToIntervalMetric(row))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lỗi đọc kết quả ClickHouse: %w", err)
	}
	return result, nil
}

func (r *clickhouseIntervalRepo) QueryByMinute(ctx context.Context, q IntervalQuery) ([]model.IntervalMetric, error) {
	if r.conn == nil {
		return nil, fmt.Errorf("ClickHouse chưa kết nối")
	}

	whereClause, args := buildWhereClause(q)
	query := fmt.Sprintf(`
SELECT
	pcid,
	toStartOfMinute(timestamp) AS minute_ts,
	min(prev_timestamp) AS first_prev_ts,
	max(timestamp) AS last_ts,
	sum(duration_sec) AS sum_duration,
	sum(delta_packets_sent) AS sum_pkts_sent,
	sum(delta_packets_received) AS sum_pkts_recv,
	sum(delta_packets_lost) AS sum_pkts_lost,
	sum(delta_bytes_sent) AS sum_bytes_sent,
	sum(delta_bytes_received) AS sum_bytes_recv,
	if(sum(delta_packets_received) > 0, sum(jitter_ms * delta_packets_received) / sum(delta_packets_received), 0.0) AS avg_jitter_ms,
	sum(delta_jitter_buffer_delay) AS sum_jb_delay,
	sum(delta_jitter_buffer_emitted_count) AS sum_jb_emitted,
	sum(delta_concealed_samples) AS sum_concealed,
	sum(delta_silent_concealed_samples) AS sum_silent,
	sum(delta_concealment_events) AS sum_events,
	sum(delta_total_samples_received) AS sum_total_samples,
	max(inbound_audio_level) AS max_in_level,
	max(outbound_audio_level) AS max_out_level,
	sum(inbound_delta_audio_energy) AS sum_in_energy,
	sum(outbound_delta_audio_energy) AS sum_out_energy,
	if(countIf(audio_rtt_ms > 0) > 0, avgIf(audio_rtt_ms, audio_rtt_ms > 0), 0.0) AS avg_rtt_ms,
	sum(delta_remote_packets_lost) AS sum_remote_lost,
	if(countIf(remote_jitter_ms > 0) > 0, avgIf(remote_jitter_ms, remote_jitter_ms > 0), 0.0) AS avg_remote_jitter_ms,
	sum(active_concealed_samples) AS sum_active_concealed
FROM interval_metrics FINAL
WHERE %s
GROUP BY pcid, minute_ts
ORDER BY pcid ASC, minute_ts ASC`, whereClause)

	if q.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", q.Limit)
	}

	rows, err := r.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("truy vấn gom theo phút ClickHouse thất bại: %w", err)
	}
	defer rows.Close()

	var result []model.IntervalMetric
	for rows.Next() {
		var (
			m        model.IntervalMetric
			minuteTS time.Time
			firstTS  time.Time
			lastTS   time.Time
		)
		if err := rows.Scan(
			&m.PCID,
			&minuteTS,
			&firstTS,
			&lastTS,
			&m.DurationSec,
			&m.DeltaPacketsSent,
			&m.DeltaPacketsReceived,
			&m.DeltaPacketsLost,
			&m.DeltaBytesSent,
			&m.DeltaBytesReceived,
			&m.JitterMs,
			&m.DeltaJitterBufferDelay,
			&m.DeltaJitterBufferEmittedCount,
			&m.DeltaConcealedSamples,
			&m.DeltaSilentConcealedSamples,
			&m.DeltaConcealmentEvents,
			&m.DeltaTotalSamplesReceived,
			&m.InboundAudioLevel,
			&m.OutboundAudioLevel,
			&m.InboundDeltaAudioEnergy,
			&m.OutboundDeltaAudioEnergy,
			&m.AudioRTTMs,
			&m.DeltaRemotePacketsLost,
			&m.RemoteJitterMs,
			&m.ActiveConcealedSamples,
		); err != nil {
			return nil, fmt.Errorf("đọc dòng gom theo phút thất bại: %w", err)
		}

		m.PrevTimestamp = firstTS
		m.Timestamp = minuteTS
		if lastTS.After(minuteTS) {
			m.Timestamp = lastTS
		}
		computeMinuteDerived(&m)
		result = append(result, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lỗi đọc kết quả gom theo phút ClickHouse: %w", err)
	}
	return result, nil
}

func buildWhereClause(q IntervalQuery) (string, []any) {
	clauses := []string{"source_key = ?"}
	args := []any{q.SourceKey}

	if q.PCID != "" {
		clauses = append(clauses, "pcid = ?")
		args = append(args, q.PCID)
	}
	if q.From != nil {
		clauses = append(clauses, "timestamp >= ?")
		args = append(args, q.From.UTC())
	}
	if q.To != nil {
		clauses = append(clauses, "timestamp <= ?")
		args = append(args, q.To.UTC())
	}
	return strings.Join(clauses, " AND "), args
}

func rowToIntervalMetric(row entity.IntervalMetricRow) model.IntervalMetric {
	return model.IntervalMetric{
		PCID:                          row.PCID,
		PrevTimestamp:                 row.PrevTimestamp,
		Timestamp:                     row.Timestamp,
		DurationSec:                   row.DurationSec,
		DeltaPacketsSent:              row.DeltaPacketsSent,
		DeltaPacketsReceived:          row.DeltaPacketsReceived,
		DeltaPacketsLost:              row.DeltaPacketsLost,
		DeltaBytesSent:                row.DeltaBytesSent,
		DeltaBytesReceived:            row.DeltaBytesReceived,
		JitterMs:                      row.JitterMs,
		DeltaJitterBufferDelay:        row.DeltaJitterBufferDelay,
		DeltaJitterBufferEmittedCount: row.DeltaJitterBufferEmittedCount,
		DeltaConcealedSamples:         row.DeltaConcealedSamples,
		DeltaSilentConcealedSamples:   row.DeltaSilentConcealedSamples,
		DeltaConcealmentEvents:        row.DeltaConcealmentEvents,
		DeltaTotalSamplesReceived:     row.DeltaTotalSamplesReceived,
		InboundAudioLevel:             row.InboundAudioLevel,
		OutboundAudioLevel:            row.OutboundAudioLevel,
		AudioLevel:                    row.AudioLevel,
		InboundDeltaAudioEnergy:       row.InboundDeltaAudioEnergy,
		OutboundDeltaAudioEnergy:      row.OutboundDeltaAudioEnergy,
		AudioRTTMs:                    row.AudioRTTMs,
		DeltaRemotePacketsLost:        row.DeltaRemotePacketsLost,
		RemoteJitterMs:                row.RemoteJitterMs,
		PacketLossRatePct:             row.PacketLossRatePct,
		InboundPacketRate:             row.InboundPacketRate,
		OutboundPacketRate:            row.OutboundPacketRate,
		InboundBitrateKbps:            row.InboundBitrateKbps,
		OutboundBitrateKbps:           row.OutboundBitrateKbps,
		JitterBufferDelayMs:           row.JitterBufferDelayMs,
		ActiveConcealedSamples:        row.ActiveConcealedSamples,
		ActiveConcealmentRatePct:      row.ActiveConcealmentRatePct,
		InboundAvgAudioEnergy:         row.InboundAvgAudioEnergy,
		OutboundAvgAudioEnergy:        row.OutboundAvgAudioEnergy,
	}
}

func computeMinuteDerived(m *model.IntervalMetric) {
	dur := m.DurationSec
	m.DurationSec = round2CH(dur)
	m.JitterMs = round2CH(m.JitterMs)
	m.AudioRTTMs = round2CH(m.AudioRTTMs)
	m.RemoteJitterMs = round2CH(m.RemoteJitterMs)
	m.AudioLevel = math.Max(m.InboundAudioLevel, m.OutboundAudioLevel)

	if totalPkts := m.DeltaPacketsReceived + m.DeltaPacketsLost; totalPkts > 0 {
		m.PacketLossRatePct = round2CH((float64(m.DeltaPacketsLost) / float64(totalPkts)) * 100.0)
	}
	if dur > 0 {
		m.InboundPacketRate = round2CH(float64(m.DeltaPacketsReceived) / dur)
		m.OutboundPacketRate = round2CH(float64(m.DeltaPacketsSent) / dur)
		m.InboundBitrateKbps = round2CH((float64(m.DeltaBytesReceived) * 8.0) / (dur * 1000.0))
		m.OutboundBitrateKbps = round2CH((float64(m.DeltaBytesSent) * 8.0) / (dur * 1000.0))
		m.InboundAvgAudioEnergy = m.InboundDeltaAudioEnergy / dur
		m.OutboundAvgAudioEnergy = m.OutboundDeltaAudioEnergy / dur
	}
	if m.DeltaJitterBufferEmittedCount > 0 {
		m.JitterBufferDelayMs = round2CH((m.DeltaJitterBufferDelay / float64(m.DeltaJitterBufferEmittedCount)) * 1000.0)
	}
	if m.DeltaTotalSamplesReceived > 0 {
		pct := (float64(m.ActiveConcealedSamples) / float64(m.DeltaTotalSamplesReceived)) * 100.0
		if pct > 100 {
			pct = 100
		} else if pct < 0 {
			pct = 0
		}
		m.ActiveConcealmentRatePct = round2CH(pct)
	}
}

func round2CH(v float64) float64 {
	return math.Round(v*100) / 100
}
