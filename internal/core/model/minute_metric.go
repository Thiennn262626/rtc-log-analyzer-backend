package model

import "time"

type MinuteMetric struct {
	PCID       string    `json:"pcid"`
	MinuteTime time.Time `json:"minuteTime"`

	PacketsReceived          int64   `json:"packetsReceived"`
	PacketsSent              int64   `json:"packetsSent"`
	PacketsLost              int64   `json:"packetsLost"`
	PacketLossRate           float64 `json:"packetLossRate"`
	BytesReceived            int64   `json:"bytesReceived"`
	BytesSent                int64   `json:"bytesSent"`
	InboundBitrateKbps       float64 `json:"inboundBitrateKbps"`
	OutboundBitrateKbps      float64 `json:"outboundBitrateKbps"`
	JitterMs                 float64 `json:"jitter"`
	JitterBufferDelayMs      float64 `json:"jitterBufferDelayDelta"`
	JitterBufferEmittedCount int64   `json:"jitterBufferEmittedCount"`
	RTTms                    float64 `json:"rttMs"`
	AudioLevel               float64 `json:"audioLevel"`
	ConcealedSamples         int64   `json:"concealedSamples"`
	SilentConcealedSamples   int64   `json:"silentConcealedSamples"`
	ConcealmentEvents        int64   `json:"concealmentEvents"`
	TotalSamplesReceived     int64   `json:"totalSamplesReceived"`
	ActiveConcealmentRatePct float64 `json:"activeConcealmentRatePct"`
	TotalAudioEnergy         float64 `json:"totalAudioEnergy"`

	PacketLossScore        float64 `json:"packetLossScore"`
	BitrateScore           float64 `json:"bitrateScore"`
	JitterScore            float64 `json:"jitterScore"`
	JitterBufferDelayScore float64 `json:"jitterBufferDelayScore"`
	ConcealmentScore       float64 `json:"concealmentScore"`
	AudioActivityScore     float64 `json:"audioActivityScore"`
	RTTScore               float64 `json:"rttScore"`
	AverageScore           float64 `json:"averageScore"`

	MOS float64 `json:"mos"`
}
