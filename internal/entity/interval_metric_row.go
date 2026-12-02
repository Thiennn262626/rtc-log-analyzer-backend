package entity

import "time"

// IntervalMetricRow là bản ghi phẳng ánh xạ với bảng interval_metrics trong ClickHouse.
type IntervalMetricRow struct {
	SourceKey string `ch:"source_key"`
	MeetingID string `ch:"meeting_id"`
	UserID    string `ch:"user_id"`
	PCID      string `ch:"pcid"`

	PrevTimestamp time.Time `ch:"prev_timestamp"`
	Timestamp     time.Time `ch:"timestamp"`
	DurationSec   float64   `ch:"duration_sec"`

	DeltaPacketsSent              int64   `ch:"delta_packets_sent"`
	DeltaPacketsReceived          int64   `ch:"delta_packets_received"`
	DeltaPacketsLost              int64   `ch:"delta_packets_lost"`
	DeltaBytesSent                int64   `ch:"delta_bytes_sent"`
	DeltaBytesReceived            int64   `ch:"delta_bytes_received"`
	JitterMs                      float64 `ch:"jitter_ms"`
	DeltaJitterBufferDelay        float64 `ch:"delta_jitter_buffer_delay"`
	DeltaJitterBufferEmittedCount int64   `ch:"delta_jitter_buffer_emitted_count"`
	DeltaConcealedSamples         int64   `ch:"delta_concealed_samples"`
	DeltaSilentConcealedSamples   int64   `ch:"delta_silent_concealed_samples"`
	DeltaConcealmentEvents        int64   `ch:"delta_concealment_events"`
	DeltaTotalSamplesReceived     int64   `ch:"delta_total_samples_received"`
	InboundAudioLevel             float64 `ch:"inbound_audio_level"`
	OutboundAudioLevel            float64 `ch:"outbound_audio_level"`
	AudioLevel                    float64 `ch:"audio_level"`
	InboundDeltaAudioEnergy       float64 `ch:"inbound_delta_audio_energy"`
	OutboundDeltaAudioEnergy      float64 `ch:"outbound_delta_audio_energy"`
	AudioRTTMs                    float64 `ch:"audio_rtt_ms"`
	DeltaRemotePacketsLost        int64   `ch:"delta_remote_packets_lost"`
	RemoteJitterMs                float64 `ch:"remote_jitter_ms"`

	PacketLossRatePct        float64 `ch:"packet_loss_rate_pct"`
	InboundPacketRate        float64 `ch:"inbound_packet_rate"`
	OutboundPacketRate       float64 `ch:"outbound_packet_rate"`
	InboundBitrateKbps       float64 `ch:"inbound_bitrate_kbps"`
	OutboundBitrateKbps      float64 `ch:"outbound_bitrate_kbps"`
	JitterBufferDelayMs      float64 `ch:"jitter_buffer_delay_ms"`
	ActiveConcealedSamples   int64   `ch:"active_concealed_samples"`
	ActiveConcealmentRatePct float64 `ch:"active_concealment_rate_pct"`
	InboundAvgAudioEnergy    float64 `ch:"inbound_avg_audio_energy"`
	OutboundAvgAudioEnergy   float64 `ch:"outbound_avg_audio_energy"`

	CreatedAt time.Time `ch:"created_at"`
}
