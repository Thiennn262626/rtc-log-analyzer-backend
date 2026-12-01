package model

import "time"

// AudioStreamStats contains the raw and computed audio stats for a single RTP stream.
type AudioStreamStats struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // "inbound-rtp" or "outbound-rtp"
	Kind      string  `json:"kind"` // "audio"
	SSRC      uint32  `json:"ssrc"`
	Timestamp float64 `json:"timestamp"`

	// Packets & Bytes
	PacketsSent      int64   `json:"packetsSent"`
	PacketsReceived  int64   `json:"packetsReceived"`
	PacketsLost      int64   `json:"packetsLost"`
	PacketsDiscarded int64   `json:"packetsDiscarded"`
	FractionLost     float64 `json:"fractionLost"`
	BytesSent        int64   `json:"bytesSent"`
	BytesReceived    int64   `json:"bytesReceived"`

	// Jitter & Buffer
	Jitter                         float64 `json:"jitter"`
	JitterBufferDelay              float64 `json:"jitterBufferDelay"`
	JitterBufferEmittedCount       int64   `json:"jitterBufferEmittedCount"`
	InsertedSamplesForDeceleration int64   `json:"insertedSamplesForDeceleration"`
	RemovedSamplesForAcceleration  int64   `json:"removedSamplesForAcceleration"`

	// Concealment
	ConcealedSamples       int64 `json:"concealedSamples"`
	SilentConcealedSamples int64 `json:"silentConcealedSamples"`
	ConcealmentEvents      int64 `json:"concealmentEvents"`

	// Audio Level & Energy
	AudioLevel           float64 `json:"audioLevel"`
	TotalSamplesReceived int64   `json:"totalSamplesReceived"`
	TotalAudioEnergy     float64 `json:"totalAudioEnergy"`

	// RTT (derived from candidate-pair or remote-inbound-rtp) in milliseconds
	AudioRTTMs float64 `json:"audio_rtt_ms"`
}

// SnapshotReport represents all audio metrics extracted from one WebRTC stats snapshot line.
type SnapshotReport struct {
	PCID                 string             `json:"pcId"`
	Timestamp            int64              `json:"ts"`
	AudioRTTMs           float64            `json:"audio_rtt_ms"`
	InboundStreams       []AudioStreamStats `json:"inboundStreams"`
	OutboundStreams      []AudioStreamStats `json:"outboundStreams"`
	RemoteInboundStreams []AudioStreamStats `json:"remoteInboundStreams"`
	MediaSources         []AudioStreamStats `json:"mediaSources"`

	//
	TotalPacketsSent                    int64   `json:"totalPacketsSent"`
	TotalPacketsReceived                int64   `json:"totalPacketsReceived"`
	TotalPacketsLost                    int64   `json:"totalPacketsLost"`
	TotalPacketsDiscarded               int64   `json:"totalPacketsDiscarded"`
	TotalBytesSent                      int64   `json:"totalBytesSent"`
	TotalBytesReceived                  int64   `json:"totalBytesReceived"`
	TotalInsertedSamplesForDeceleration int64   `json:"totalInsertedSamplesForDeceleration"`
	TotalRemovedSamplesForAcceleration  int64   `json:"totalRemovedSamplesForAcceleration"`
	TotalRemotePacketsLost              int64   `json:"totalRemotePacketsLost"`
	AvgRemoteJitter                     float64 `json:"avgRemoteJitter"`
	AvgRemoteFractionLostPct            float64 `json:"avgRemoteFractionLostPct"`

	//
	AvgJitter             float64 `json:"avgJitter"`
	AvgJitterBufferDelay  float64 `json:"avgJitterBufferDelay"`
	AvgJitterEmittedCount float64 `json:"avgJitterEmittedCount"`

	//
	AvgAudioLevel         float64 `json:"avgAudioLevel"`
	TotalConcealedSamples int64   `json:"totalConcealedSamples"`
}

// SessionSummary aggregates overall quality metrics across all analyzed minutes.
type SessionSummary struct {
	DurationMinutes          int        `json:"durationMinutes"`
	TotalSnapshots           int        `json:"totalSnapshots"`
	PCIDs                    []string   `json:"pcIds"`
	StartTime                *time.Time `json:"startTime,omitempty"`
	EndTime                  *time.Time `json:"endTime,omitempty"`
	TotalPacketsReceived                int64      `json:"totalPacketsReceived"`
	TotalPacketsSent                    int64      `json:"totalPacketsSent"`
	TotalPacketsLost                    int64      `json:"totalPacketsLost"`
	TotalPacketsDiscarded               int64      `json:"totalPacketsDiscarded"`
	OverallPacketLossRatePct            float64    `json:"overallPacketLossRatePct"`
	TotalRemotePacketsLost              int64      `json:"totalRemotePacketsLost"`
	AvgRemoteFractionLostPct            float64    `json:"avgRemoteFractionLostPct"`
	AvgRemoteJitterMs                   float64    `json:"avgRemoteJitterMs"`
	TotalBytesReceived                  int64      `json:"totalBytesReceived"`
	TotalBytesSent                      int64      `json:"totalBytesSent"`
	AvgInboundBitrateKbps               float64    `json:"avgInboundBitrateKbps"`
	AvgOutboundBitrateKbps              float64    `json:"avgOutboundBitrateKbps"`
	AvgRTTMs                            float64    `json:"avgRttMs"`
	MaxRTTMs                            float64    `json:"maxRttMs"`
	MaxP95RTTMs                         float64    `json:"maxP95RttMs"`
	AvgJitterMs                         float64    `json:"avgJitterMs"`
	MaxJitterMs                         float64    `json:"maxJitterMs"`
	AvgJitterBufferDelayMs              float64    `json:"avgJitterBufferDelayMs"`
	MaxJitterBufferDelayMs              float64    `json:"maxJitterBufferDelayMs"`
	TotalInsertedSamplesForDeceleration int64      `json:"totalInsertedSamplesForDeceleration"`
	TotalRemovedSamplesForAcceleration  int64      `json:"totalRemovedSamplesForAcceleration"`
	AvgActiveConcealmentPct             float64    `json:"avgActiveConcealmentPct"`
	MaxActiveConcealmentPct             float64    `json:"maxActiveConcealmentPct"`
	TotalConcealmentEvents              int64      `json:"totalConcealmentEvents"`
	TotalDegradedSeconds                float64    `json:"totalDegradedSeconds"`
	AvgAudioLevel                       float64    `json:"avgAudioLevel"`
	TotalAudioEnergy                    float64    `json:"totalAudioEnergy"`
	AverageScore                        float64    `json:"averageScore"`
	AverageMOS                          float64    `json:"averageMos"`
	MinMOS                              float64    `json:"minMos"`
	WorstMinute                         *time.Time `json:"worstMinute,omitempty"`
}

// AnalyzeResult holds the structured output produced by the analyzer pipeline.
type AnalyzeResult struct {
	Source   string                    `json:"source"`
	GroupBy  string                    `json:"groupBy"`
	Summary  SessionSummary            `json:"summary"`
	Timeline []MinuteMetric            `json:"timeline"`
	ByPCID   map[string][]MinuteMetric `json:"byPcid,omitempty"`
}
