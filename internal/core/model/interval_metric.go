package model

import "time"

// IntervalMetric biểu diễn toàn bộ chỉ số đo được trên một nhịp giữa hai snapshot liên tiếp của cùng một PCID.
type IntervalMetric struct {
	PCID          string    `json:"pcid"`
	PrevTimestamp time.Time `json:"prevTimestamp"`
	Timestamp     time.Time `json:"timestamp"`
	DurationSec   float64   `json:"durationSec"`

	// Giá trị delta và gauge gốc của nhịp (15 thông số cốt lõi + remote-inbound)
	DeltaPacketsSent               int64   `json:"deltaPacketsSent"`
	DeltaPacketsReceived           int64   `json:"deltaPacketsReceived"`
	DeltaPacketsLost               int64   `json:"deltaPacketsLost"`
	DeltaBytesSent                 int64   `json:"deltaBytesSent"`
	DeltaBytesReceived             int64   `json:"deltaBytesReceived"`
	JitterMs                       float64 `json:"jitterMs"`
	DeltaJitterBufferDelay         float64 `json:"deltaJitterBufferDelay"`
	DeltaJitterBufferEmittedCount  int64   `json:"deltaJitterBufferEmittedCount"`
	DeltaConcealedSamples          int64   `json:"deltaConcealedSamples"`
	DeltaSilentConcealedSamples    int64   `json:"deltaSilentConcealedSamples"`
	DeltaConcealmentEvents         int64   `json:"deltaConcealmentEvents"`
	DeltaTotalSamplesReceived      int64   `json:"deltaTotalSamplesReceived"`
	InboundAudioLevel              float64 `json:"inboundAudioLevel"`
	OutboundAudioLevel             float64 `json:"outboundAudioLevel"`
	AudioLevel                     float64 `json:"audioLevel"`
	InboundDeltaAudioEnergy        float64 `json:"inboundDeltaAudioEnergy"`
	OutboundDeltaAudioEnergy       float64 `json:"outboundDeltaAudioEnergy"`
	AudioRTTMs                     float64 `json:"audioRttMs"`
	DeltaRemotePacketsLost         int64   `json:"deltaRemotePacketsLost"`
	RemoteJitterMs                 float64 `json:"remoteJitterMs"`

	// Chỉ số dẫn xuất phục vụ chẩn đoán chất lượng
	PacketLossRatePct        float64 `json:"packetLossRatePct"`
	InboundPacketRate        float64 `json:"inboundPacketRate"`
	OutboundPacketRate       float64 `json:"outboundPacketRate"`
	InboundBitrateKbps       float64 `json:"inboundBitrateKbps"`
	OutboundBitrateKbps      float64 `json:"outboundBitrateKbps"`
	JitterBufferDelayMs      float64 `json:"jitterBufferDelayMs"`
	ActiveConcealedSamples   int64   `json:"activeConcealedSamples"`
	ActiveConcealmentRatePct float64 `json:"activeConcealmentRatePct"`
	InboundAvgAudioEnergy    float64 `json:"inboundAvgAudioEnergy"`
	OutboundAvgAudioEnergy   float64 `json:"outboundAvgAudioEnergy"`
}
