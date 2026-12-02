package model

import "time"

// AudioStreamStats chứa chỉ số audio thô của một luồng RTP hoặc nguồn thu audio.
type AudioStreamStats struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // "inbound-rtp", "outbound-rtp", "remote-inbound-rtp" hoặc "media-source"
	Kind      string  `json:"kind"` // "audio"
	SSRC      uint32  `json:"ssrc"`
	Timestamp float64 `json:"timestamp"`

	// Gói tin và dung lượng
	PacketsSent     int64 `json:"packetsSent"`
	PacketsReceived int64 `json:"packetsReceived"`
	PacketsLost     int64 `json:"packetsLost"`
	BytesSent       int64 `json:"bytesSent"`
	BytesReceived   int64 `json:"bytesReceived"`

	// Jitter và bộ đệm
	Jitter                   float64 `json:"jitter"`
	JitterBufferDelay        float64 `json:"jitterBufferDelay"`
	JitterBufferEmittedCount int64   `json:"jitterBufferEmittedCount"`

	// Bù mất gói (concealment)
	ConcealedSamples       int64 `json:"concealedSamples"`
	SilentConcealedSamples int64 `json:"silentConcealedSamples"`
	ConcealmentEvents      int64 `json:"concealmentEvents"`

	// Mức âm lượng và năng lượng
	AudioLevel           float64 `json:"audioLevel"`
	TotalSamplesReceived int64   `json:"totalSamplesReceived"`
	TotalAudioEnergy     float64 `json:"totalAudioEnergy"`

	// RTT tính theo mili-giây (từ candidate-pair hoặc remote-inbound-rtp)
	AudioRTTMs float64 `json:"audio_rtt_ms"`
}

// SnapshotReport chứa toàn bộ chỉ số audio trích xuất từ một bản ghi WebRTC stats.
type SnapshotReport struct {
	PCID                 string             `json:"pcId"`
	Timestamp            int64              `json:"ts"`
	AudioRTTMs           float64            `json:"audio_rtt_ms"`
	InboundStreams       []AudioStreamStats `json:"inboundStreams"`
	OutboundStreams      []AudioStreamStats `json:"outboundStreams"`
	RemoteInboundStreams []AudioStreamStats `json:"remoteInboundStreams"`
	MediaSources         []AudioStreamStats `json:"mediaSources"`
}

// SessionSummary tổng hợp các chỉ số thô và delta trên toàn bộ phiên phân tích.
type SessionSummary struct {
	TotalSnapshots                int        `json:"totalSnapshots"`
	TotalIntervals                int        `json:"totalIntervals"`
	PCIDs                         []string   `json:"pcIds"`
	PrimaryPCID                   string     `json:"primaryPcid,omitempty"`
	StartTime                     *time.Time `json:"startTime,omitempty"`
	EndTime                       *time.Time `json:"endTime,omitempty"`
	AvgIntervalSec                float64    `json:"avgIntervalSec"`
	TotalPacketsReceived          int64      `json:"totalPacketsReceived"`
	TotalPacketsSent              int64      `json:"totalPacketsSent"`
	TotalPacketsLost              int64      `json:"totalPacketsLost"`
	TotalRemotePacketsLost        int64      `json:"totalRemotePacketsLost"`
	OverallPacketLossRatePct      float64    `json:"overallPacketLossRatePct"`
	TotalBytesReceived            int64      `json:"totalBytesReceived"`
	TotalBytesSent                int64      `json:"totalBytesSent"`
	AvgInboundBitrateKbps         float64    `json:"avgInboundBitrateKbps"`
	AvgOutboundBitrateKbps        float64    `json:"avgOutboundBitrateKbps"`
	AvgRTTMs                      float64    `json:"avgRttMs"`
	MaxRTTMs                      float64    `json:"maxRttMs"`
	P95RTTMs                      float64    `json:"p95RttMs"`
	AvgJitterMs                   float64    `json:"avgJitterMs"`
	MaxJitterMs                   float64    `json:"maxJitterMs"`
	P95JitterMs                   float64    `json:"p95JitterMs"`
	AvgJitterBufferDelayMs        float64    `json:"avgJitterBufferDelayMs"`
	MaxJitterBufferDelayMs        float64    `json:"maxJitterBufferDelayMs"`
	TotalConcealedSamples         int64      `json:"totalConcealedSamples"`
	TotalSilentConcealedSamples   int64      `json:"totalSilentConcealedSamples"`
	TotalActiveConcealedSamples   int64      `json:"totalActiveConcealedSamples"`
	TotalConcealmentEvents        int64      `json:"totalConcealmentEvents"`
	TotalSamplesReceived          int64      `json:"totalSamplesReceived"`
	OverallActiveConcealmentPct   float64    `json:"overallActiveConcealmentPct"`
	InboundTotalAudioEnergy       float64    `json:"inboundTotalAudioEnergy"`
	OutboundTotalAudioEnergy      float64    `json:"outboundTotalAudioEnergy"`
}

// AnalyzeResult là kết quả đầu ra của pipeline phân tích theo từng nhịp log.
type AnalyzeResult struct {
	Source   string                      `json:"source"`
	GroupBy  string                      `json:"groupBy"`
	Summary  SessionSummary              `json:"summary"`
	Timeline []IntervalMetric            `json:"timeline"`
	ByPCID   map[string][]IntervalMetric `json:"byPcid,omitempty"`
}
