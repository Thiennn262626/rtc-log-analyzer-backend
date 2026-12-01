package model

import "time"

type MinuteMetric struct {
	PCID       string    `json:"pcid"`
	MinuteTime time.Time `json:"minuteTime"`

	//
	PacketsReceived     int64   `json:"packetsReceived"`
	PacketsSent         int64   `json:"packetsSent"`
	PacketsLost         int64   `json:"packetsLost"`
	PacketLossRate      float64 `json:"packetLossRate"`
	JitterMs            float64 `json:"jitter"`
	JitterBufferDelayMs float64 `json:"jitterBufferDelayDelta"`
	RTTms               float64 `json:"rttMs"`
	AudioLevel          float64 `json:"audioLevel"`
	//Concealed
	//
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
