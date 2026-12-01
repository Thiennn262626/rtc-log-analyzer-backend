package model

import "time"

type MinuteMetric struct {
	PCID       string    `json:"pcid"`
	MinuteTime time.Time `json:"minuteTime"`

	PacketsReceived                int64   `json:"packetsReceived"`
	PacketsSent                    int64   `json:"packetsSent"`
	PacketsLost                    int64   `json:"packetsLost"`
	PacketsDiscarded               int64   `json:"packetsDiscarded"`
	PacketLossRate                 float64 `json:"packetLossRate"`
	MaxPacketLossRate              float64 `json:"maxPacketLossRate"`
	P95PacketLossRate              float64 `json:"p95PacketLossRate"`
	PacketLossStdDev               float64 `json:"packetLossStdDev"`
	RemotePacketsLost              int64   `json:"remotePacketsLost"`
	RemoteFractionLostPct          float64 `json:"remoteFractionLostPct"`
	RemoteJitterMs                 float64 `json:"remoteJitterMs"`
	BytesReceived                  int64   `json:"bytesReceived"`
	BytesSent                      int64   `json:"bytesSent"`
	InboundBitrateKbps             float64 `json:"inboundBitrateKbps"`
	OutboundBitrateKbps            float64 `json:"outboundBitrateKbps"`
	JitterMs                       float64 `json:"jitter"`
	MaxJitterMs                    float64 `json:"maxJitterMs"`
	P95JitterMs                    float64 `json:"p95JitterMs"`
	JitterStdDevMs                 float64 `json:"jitterStdDevMs"`
	JitterBufferDelayMs            float64 `json:"jitterBufferDelayDelta"`
	JitterBufferEmittedCount       int64   `json:"jitterBufferEmittedCount"`
	InsertedSamplesForDeceleration int64   `json:"insertedSamplesForDeceleration"`
	RemovedSamplesForAcceleration  int64   `json:"removedSamplesForAcceleration"`
	RTTms                          float64 `json:"rttMs"`
	MaxRTTMs                       float64 `json:"maxRttMs"`
	P95RTTMs                       float64 `json:"p95RttMs"`
	RTTStdDevMs                    float64 `json:"rttStdDevMs"`
	AudioLevel                     float64 `json:"audioLevel"`
	ConcealedSamples               int64   `json:"concealedSamples"`
	SilentConcealedSamples         int64   `json:"silentConcealedSamples"`
	ConcealmentEvents              int64   `json:"concealmentEvents"`
	TotalSamplesReceived           int64   `json:"totalSamplesReceived"`
	ActiveConcealmentRatePct       float64 `json:"activeConcealmentRatePct"`
	TotalAudioEnergy               float64 `json:"totalAudioEnergy"`
	DegradedSeconds                float64 `json:"degradedSeconds"`

	PacketLossScore        float64 `json:"packetLossScore"`
	BitrateScore           float64 `json:"bitrateScore"`
	JitterScore            float64 `json:"jitterScore"`
	JitterBufferDelayScore float64 `json:"jitterBufferDelayScore"`
	ConcealmentScore       float64 `json:"concealmentScore"`
	AudioActivityScore     float64 `json:"audioActivityScore"`
	RTTScore               float64 `json:"rttScore"`
	AverageScore           float64 `json:"averageScore"`

	MOS    float64 `json:"mos"`
	MinMOS float64 `json:"minMos"`
}
