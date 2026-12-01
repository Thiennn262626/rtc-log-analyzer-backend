package analyzer

import (
	"math"
	"sort"
	"time"
	"webrtc-log-analyzer/internal/core/model"
)

// Scorer evaluates aggregated 1-minute WebRTC delta metrics into a scored MinuteMetric and MOS.
type Scorer interface {
	ScoreMinute(pcid string, data MinuteData, bucketTimestampMs int64) model.MinuteMetric
	CalculateMOS(rttMs, jitterMs, packetLossPct float64) float64
}

type defaultScorer struct{}

// NewScorer returns the default WebRTC audio quality scorer.
func NewScorer() Scorer {
	return &defaultScorer{}
}

func (s *defaultScorer) ScoreMinute(pcid string, m MinuteData, ts int64) model.MinuteMetric {
	packetLossRate := safeDiv(float64(m.packetsLost), float64(m.packetsReceived+m.packetsLost)) * 100.0
	rttAvg := safeDiv(m.sumRTTMs, float64(m.rttSamples))
	jitterAvgMs := safeDiv(m.sumJitter, float64(m.jitterSamples)) * 1000
	jitterBufferDelayAvgMs := safeDiv(m.jitterBufferDelay, float64(m.jitterBufferEmittedCount)) * 1000

	inboundAudioLevelAvg := safeDiv(m.sumAudioLevel, float64(m.audioLvlSamples))
	mediaAudioLevelAvg := safeDiv(m.mediaSumAudioLevel, float64(m.mediaAudioLvlSamples))
	audioLevelAvg := math.Max(inboundAudioLevelAvg, mediaAudioLevelAvg)

	inboundBitrateKbps := safeDiv(float64(m.bytesReceived)*8.0, m.inboundActiveSeconds*1000.0)
	outboundBitrateKbps := safeDiv(float64(m.bytesSent)*8.0, m.outboundActiveSeconds*1000.0)

	activeConcealed := m.concealedSamples - m.silentConcealedSamples
	if activeConcealed < 0 {
		activeConcealed = 0
	}
	activeConcealPct := clamp(safeDiv(float64(activeConcealed), float64(m.totalSamplesReceived))*100.0, 0.0, 100.0)

	lossScore := scorePacketLoss(packetLossRate)
	rttScore := scoreRTT(rttAvg)
	jitterScore := scoreJitter(jitterAvgMs)
	jbScore := scoreJitterBufferDelay(jitterBufferDelayAvgMs, m.packetsReceived)
	concealScore := scoreConcealment(activeConcealPct)
	bitrateScore := scoreBitrate(inboundBitrateKbps, outboundBitrateKbps, m.packetsReceived, m.packetsSent)
	activityScore := scoreAudioActivity(audioLevelAvg, m.totalAudioEnergy, m.packetsReceived, m.packetsSent)

	avg := (lossScore + rttScore + jitterScore + jbScore + concealScore + bitrateScore + activityScore) / 7.0
	mos := s.CalculateMOS(rttAvg, jitterAvgMs, packetLossRate)

	maxRTT := sliceMax(m.rtts)
	if maxRTT == 0 && m.maxRTTMs > 0 {
		maxRTT = m.maxRTTMs
	}
	minMOS := mos
	if len(m.intervalMOSs) > 0 {
		minMOS = sliceMin(m.intervalMOSs)
	}

	remoteJitterAvgMs := safeDiv(m.sumRemoteJitter, float64(m.remoteJitterSamples)) * 1000.0
	remoteFractionLostPct := safeDiv(m.sumRemoteFractionLost, float64(m.remoteFractionSamples)) * 100.0

	return model.MinuteMetric{
		PCID:       pcid,
		MinuteTime: time.UnixMilli(ts),

		PacketsReceived:                m.packetsReceived,
		PacketsSent:                    m.packetsSent,
		PacketsLost:                    m.packetsLost,
		PacketsDiscarded:               m.packetsDiscarded,
		PacketLossRate:                 packetLossRate,
		MaxPacketLossRate:              round2(sliceMax(m.intervalLossPcts)),
		P95PacketLossRate:              round2(slicePercentile(m.intervalLossPcts, 95)),
		PacketLossStdDev:               round2(sliceStdDev(m.intervalLossPcts)),
		RemotePacketsLost:              m.remotePacketsLost,
		RemoteFractionLostPct:          round2(remoteFractionLostPct),
		RemoteJitterMs:                 round2(remoteJitterAvgMs),
		BytesReceived:                  m.bytesReceived,
		BytesSent:                      m.bytesSent,
		InboundBitrateKbps:             round2(inboundBitrateKbps),
		OutboundBitrateKbps:            round2(outboundBitrateKbps),
		JitterMs:                       jitterAvgMs,
		MaxJitterMs:                    round2(sliceMax(m.jitters)),
		P95JitterMs:                    round2(slicePercentile(m.jitters, 95)),
		JitterStdDevMs:                 round2(sliceStdDev(m.jitters)),
		JitterBufferDelayMs:            jitterBufferDelayAvgMs,
		JitterBufferEmittedCount:       m.jitterBufferEmittedCount,
		InsertedSamplesForDeceleration: m.insertedSamplesForDeceleration,
		RemovedSamplesForAcceleration:  m.removedSamplesForAcceleration,
		RTTms:                          rttAvg,
		MaxRTTMs:                       round2(maxRTT),
		P95RTTMs:                       round2(slicePercentile(m.rtts, 95)),
		RTTStdDevMs:                    round2(sliceStdDev(m.rtts)),
		AudioLevel:                     audioLevelAvg,
		ConcealedSamples:               m.concealedSamples,
		SilentConcealedSamples:         m.silentConcealedSamples,
		ConcealmentEvents:              m.concealmentEvents,
		TotalSamplesReceived:           m.totalSamplesReceived,
		ActiveConcealmentRatePct:       round2(activeConcealPct),
		TotalAudioEnergy:               m.totalAudioEnergy,
		DegradedSeconds:                round2(math.Min(60.0, m.degradedSeconds)),

		PacketLossScore:        round2(lossScore),
		BitrateScore:           round2(bitrateScore),
		JitterScore:            round2(jitterScore),
		JitterBufferDelayScore: round2(jbScore),
		ConcealmentScore:       round2(concealScore),
		AudioActivityScore:     round2(activityScore),
		RTTScore:               round2(rttScore),
		AverageScore:           round2(avg),

		MOS:    mos,
		MinMOS: round2(minMOS),
	}
}

func (s *defaultScorer) CalculateMOS(rttMs, jitterMs, packetLossPct float64) float64 {
	return CalculateMOS(rttMs, jitterMs, packetLossPct)
}

// CalculateMOS computes Mean Opinion Score (1.0 - 4.5) using the ITU-T G.107 E-model approximation.
func CalculateMOS(rttMs, jitterMs, packetLossPct float64) float64 {
	// One-way effective latency: half RTT + jitter buffer overhead + codec/packetization baseline (10ms)
	effectiveDelay := (rttMs / 2.0) + (jitterMs * 2.0) + 10.0

	var delayImpairment float64
	if effectiveDelay < 160.0 {
		delayImpairment = effectiveDelay / 40.0
	} else {
		delayImpairment = (effectiveDelay - 120.0) / 10.0
	}

	lossImpairment := 95.0 * (packetLossPct / (packetLossPct + 24.0))

	rFactor := 94.2 - delayImpairment - lossImpairment
	rFactor = clamp(rFactor, 0.0, 100.0)

	if rFactor <= 0 {
		return 1.0
	}
	mos := 1.0 + 0.035*rFactor + rFactor*(rFactor-60.0)*(100.0-rFactor)*7e-6
	return round2(clamp(mos, 1.0, 4.5))
}

// scorePacketLoss 0.5% - 0.9%
func scorePacketLoss(lossPct float64) float64 {
	return linearScore(lossPct, 0.5, 0.9)
}

// scoreRTT 200ms - 300ms
func scoreRTT(rttMs float64) float64 {
	return linearScore(rttMs, 200, 300)
}

// scoreJitter 10ms - 30ms
func scoreJitter(jitterMs float64) float64 {
	return linearScore(jitterMs, 10.0, 30.0)
}

// scoreJitterBufferDelay maps <= 80ms -> 100, >= 400ms -> 0.
func scoreJitterBufferDelay(delayMs float64, pktsRecv int64) float64 {
	if pktsRecv == 0 && delayMs == 0 {
		return 100.0
	}
	return linearScore(delayMs, 80.0, 400.0)
}

// scoreConcealment maps <= 1% active speech concealment -> 100, >= 15% -> 0.
func scoreConcealment(activeConcealPct float64) float64 {
	return linearScore(activeConcealPct, 1.0, 15.0)
}

// scoreBitrate evaluates Opus audio throughput (healthy voice stream is typically >= 16-32 kbps).
func scoreBitrate(inKbps, outKbps float64, pktsRecv, pktsSent int64) float64 {
	if pktsRecv == 0 && pktsSent == 0 {
		return 0.0
	}
	activeMax := math.Max(inKbps, outKbps)
	switch {
	case activeMax >= 24.0:
		return 100.0
	case activeMax >= 12.0:
		// 12 kbps -> 80, 24 kbps -> 100
		return 80.0 + ((activeMax-12.0)/12.0)*20.0
	case activeMax > 0:
		return (activeMax / 12.0) * 80.0
	default:
		return 0.0
	}
}

// scoreAudioActivity checks whether audio energy / microphone or speaker signal is present.
func scoreAudioActivity(audioLevel, totalEnergy float64, pktsRecv, pktsSent int64) float64 {
	if pktsRecv == 0 && pktsSent == 0 {
		return 0.0
	}
	if totalEnergy <= 0 && audioLevel <= 0 {
		// Packets flowed, but audio signal is completely silent
		return 50.0
	}
	if audioLevel >= 0.01 || totalEnergy >= 0.01 {
		return 100.0
	}
	// Very low but detectable audio energy (e.g., quiet background or low mic gain)
	return 80.0
}

// linearScore returns 100 when val <= goodMax, 0 when val >= badMin, and interpolates linearly in between.
func linearScore(val, goodMax, badMin float64) float64 {
	if val <= goodMax {
		return 100.0
	}
	if val >= badMin {
		return 0.0
	}
	return ((badMin - val) / (badMin - goodMax)) * 100.0
}

func clamp(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func safeDiv(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func sliceMin(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	minVal := vals[0]
	for _, v := range vals[1:] {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}

func sliceMax(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	maxVal := vals[0]
	for _, v := range vals[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

func slicePercentile(vals []float64, p float64) float64 {
	n := len(vals)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return vals[0]
	}
	sorted := make([]float64, n)
	copy(sorted, vals)
	sort.Float64s(sorted)

	pos := clamp(p/100.0, 0.0, 1.0) * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	weight := pos - float64(lo)
	return sorted[lo]*(1.0-weight) + sorted[hi]*weight
}

func sliceStdDev(vals []float64) float64 {
	n := len(vals)
	if n <= 1 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean := sum / float64(n)

	var sqDiff float64
	for _, v := range vals {
		d := v - mean
		sqDiff += d * d
	}
	return math.Sqrt(sqDiff / float64(n))
}
