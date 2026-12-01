package analyzer

import (
	"math"
	"sort"
	"webrtc-log-analyzer/internal/core/model"
)

// 48kHz
const opusSampleRate = 48000

type streamKey struct {
	pcID       string
	streamType string
	ssrc       uint32
	id         string
}

type streamState struct {
	lastStats model.AudioStreamStats
	lastTS    int64
}
type MinuteBucket struct {
	bucketTimestampMs int64
	byPCID            map[string]*MinuteData
}
type MinuteData struct {
	sampleCount int

	// Sum of time intervals for bitrate calculation
	inboundActiveSeconds  float64
	outboundActiveSeconds float64

	// Delta counters
	packetsSent              int64
	packetsReceived          int64
	packetsLost              int64
	bytesSent                int64
	bytesReceived            int64
	jitterBufferDelay        float64
	jitterBufferEmittedCount int64
	concealedSamples         int64
	silentConcealedSamples   int64
	concealmentEvents        int64
	totalSamplesReceived     int64
	totalAudioEnergy         float64

	// Gauges for averaging within the minute
	sumJitter            float64
	jitterSamples        int
	sumAudioLevel        float64
	audioLvlSamples      int
	mediaSumAudioLevel   float64
	mediaAudioLvlSamples int
	sumRTTMs             float64
	rttSamples           int
	maxRTTMs             float64
}

type MinuteAggregator struct {
	prevStreams map[streamKey]streamState
	buckets     map[int64]*MinuteBucket
	pcIDs       map[string]struct{}

	//
	snapshotCount int
	firstTS       int64
	lastTS        int64
}

func NewMinuteAggregator() *MinuteAggregator {
	return &MinuteAggregator{
		prevStreams: make(map[streamKey]streamState),
		pcIDs:       make(map[string]struct{}),
		buckets:     make(map[int64]*MinuteBucket),
	}
}

func (a *MinuteAggregator) updateMeta(report model.SnapshotReport) {
	// update ts
	ts := report.Timestamp
	if ts <= 0 {
		return
	}

	if a.firstTS == 0 || ts < a.firstTS {
		a.firstTS = ts
	}
	if a.lastTS == 0 || ts > a.lastTS {
		a.lastTS = ts
	}

	// update snapCount
	a.snapshotCount++

	//
	if report.PCID != "" {
		a.pcIDs[report.PCID] = struct{}{}
	}
}

// Hàm 1: Hứng từng SnapshotReport từ Parser đẩy sang
func (a *MinuteAggregator) AddSReport(report model.SnapshotReport) {
	//
	ts := report.Timestamp
	if ts <= 0 || report.PCID == "" {
		return
	}

	a.updateMeta(report)

	//
	bucketTS := (report.Timestamp / 60000) * 60000
	currBucket, ok := a.buckets[bucketTS]
	if !ok {
		currBucket = &MinuteBucket{
			bucketTimestampMs: bucketTS,
			byPCID:            make(map[string]*MinuteData),
		}
		a.buckets[bucketTS] = currBucket
	}

	delta, ok := currBucket.byPCID[report.PCID]
	if !ok {
		delta = &MinuteData{}
		currBucket.byPCID[report.PCID] = delta
	}

	delta.sampleCount++

	if report.AudioRTTMs > 0 {
		delta.sumRTTMs += report.AudioRTTMs
		delta.rttSamples++
		if delta.maxRTTMs < report.AudioRTTMs {
			delta.maxRTTMs = report.AudioRTTMs
		}
	}

	//1. luong tinh delta cho inbound
	var snapInboundSec float64
	for _, curr := range report.InboundStreams {
		key := streamKey{
			pcID:       report.PCID,
			streamType: curr.Type,
			ssrc:       curr.SSRC,
		}
		if curr.SSRC == 0 {
			key.id = curr.ID
		}

		prevState, exists := a.prevStreams[key]
		// gia tri delta giu 2 stats
		var (
			dPacketsLost              int64
			dPacketsReceived          int64
			dBytesReceived            int64
			dJitterBufferDelay        float64
			dJitterBufferEmittedCount int64
			dConcealedSamples         int64
			dSilentConcealedSamples   int64
			dConcealmentEvents        int64
			dTotalSamplesReceived     int64
			dTotalAudioEnergy         float64
			intervalSecs              float64
		)
		if !exists {
			//	neu chua ton tai state truoc do thi delta se la curr
			dPacketsReceived = curr.PacketsReceived
			dPacketsLost = curr.PacketsLost
			dBytesReceived = curr.BytesReceived
			dJitterBufferDelay = curr.JitterBufferDelay
			dJitterBufferEmittedCount = curr.JitterBufferEmittedCount
			dConcealedSamples = curr.ConcealedSamples
			dSilentConcealedSamples = curr.SilentConcealedSamples
			dConcealmentEvents = curr.ConcealmentEvents
			dTotalSamplesReceived = curr.TotalSamplesReceived
			dTotalAudioEnergy = curr.TotalAudioEnergy

			sampleSecs := float64(dTotalSamplesReceived) / opusSampleRate
			packetSecs := float64(dPacketsReceived) * 0.02
			intervalSecs = math.Min(60.0, math.Max(sampleSecs, packetSecs))
		} else {
			// neu truoc do co state thi tinh delta cua 2 state
			dPacketsReceived = calcDeltaInt64(curr.PacketsReceived, prevState.lastStats.PacketsReceived)
			dPacketsLost = calcDeltaInt64(curr.PacketsLost, prevState.lastStats.PacketsLost)
			dBytesReceived = calcDeltaInt64(curr.BytesReceived, prevState.lastStats.BytesReceived)
			dJitterBufferDelay = calcDeltaF64(curr.JitterBufferDelay, prevState.lastStats.JitterBufferDelay)
			dJitterBufferEmittedCount = calcDeltaInt64(curr.JitterBufferEmittedCount, prevState.lastStats.JitterBufferEmittedCount)
			dConcealedSamples = calcDeltaInt64(curr.ConcealedSamples, prevState.lastStats.ConcealedSamples)
			dSilentConcealedSamples = calcDeltaInt64(curr.SilentConcealedSamples, prevState.lastStats.SilentConcealedSamples)
			dConcealmentEvents = calcDeltaInt64(curr.ConcealmentEvents, prevState.lastStats.ConcealmentEvents)
			dTotalSamplesReceived = calcDeltaInt64(curr.TotalSamplesReceived, prevState.lastStats.TotalSamplesReceived)
			dTotalAudioEnergy = calcDeltaF64(curr.TotalAudioEnergy, prevState.lastStats.TotalAudioEnergy)

			if report.Timestamp > prevState.lastTS {
				intervalSecs = float64(report.Timestamp-prevState.lastTS) / 1000.0
			}
		}
		//cong don delta nho vao delta lon
		delta.packetsReceived += dPacketsReceived
		delta.packetsLost += dPacketsLost
		delta.bytesReceived += dBytesReceived
		delta.jitterBufferDelay += dJitterBufferDelay
		delta.jitterBufferEmittedCount += dJitterBufferEmittedCount
		delta.concealedSamples += dConcealedSamples
		delta.silentConcealedSamples += dSilentConcealedSamples
		delta.concealmentEvents += dConcealmentEvents
		delta.totalSamplesReceived += dTotalSamplesReceived
		delta.totalAudioEnergy += dTotalAudioEnergy

		if intervalSecs > snapInboundSec && (dPacketsReceived > 0 || dBytesReceived > 0) {
			snapInboundSec = intervalSecs
		}
		if dPacketsReceived > 0 {
			delta.sumJitter += curr.Jitter
			delta.jitterSamples++
			if curr.AudioLevel > 0 {
				delta.sumAudioLevel += curr.AudioLevel
				delta.audioLvlSamples++
			}
		}

		a.prevStreams[key] = streamState{
			lastStats: curr,
			lastTS:    report.Timestamp,
		}
	}
	delta.inboundActiveSeconds += snapInboundSec

	// 2.luong tinh delta cho Outbound
	var snapOutboundSec float64
	for _, curr := range report.OutboundStreams {
		key := streamKey{
			pcID:       report.PCID,
			streamType: curr.Type,
			ssrc:       curr.SSRC,
		}
		if curr.SSRC == 0 {
			key.id = curr.ID
		}

		prevState, exists := a.prevStreams[key]
		// gia tri delta giu 2 stats
		var (
			dPacketsSent int64
			dBytesSent   int64
			intervalSecs float64
		)
		if !exists {
			dPacketsSent = curr.PacketsSent
			dBytesSent = curr.BytesSent
			if dPacketsSent > 0 {
				intervalSecs = math.Min(60.0, float64(dPacketsSent)*0.02)
			}
		} else {
			dPacketsSent = calcDeltaInt64(curr.PacketsSent, prevState.lastStats.PacketsSent)
			dBytesSent = calcDeltaInt64(curr.BytesSent, prevState.lastStats.BytesSent)
			if report.Timestamp > prevState.lastTS {
				intervalSecs = float64(report.Timestamp-prevState.lastTS) / 1000.0
			}
		}
		delta.packetsSent += dPacketsSent
		delta.bytesSent += dBytesSent
		if intervalSecs > snapOutboundSec && (dPacketsSent > 0 || dBytesSent > 0) {
			snapOutboundSec = intervalSecs
		}

		a.prevStreams[key] = streamState{
			lastStats: curr,
			lastTS:    report.Timestamp,
		}
	}
	delta.outboundActiveSeconds += snapOutboundSec

	// 3. luong tinh delta cho media-source (mic audioLevel & totalAudioEnergy)
	for _, curr := range report.MediaSources {
		key := streamKey{
			pcID:       report.PCID,
			streamType: curr.Type,
			id:         curr.ID,
		}

		prevState, exists := a.prevStreams[key]
		var dEnergy float64
		if !exists {
			dEnergy = curr.TotalAudioEnergy
		} else {
			dEnergy = calcDeltaF64(curr.TotalAudioEnergy, prevState.lastStats.TotalAudioEnergy)
		}
		delta.totalAudioEnergy += dEnergy

		if curr.AudioLevel > 0 {
			delta.mediaSumAudioLevel += curr.AudioLevel
			delta.mediaAudioLvlSamples++
		}

		a.prevStreams[key] = streamState{
			lastStats: curr,
			lastTS:    report.Timestamp,
		}
	}
}

func (a *MinuteAggregator) SnapshotCount() int {
	return a.snapshotCount
}

func (a *MinuteAggregator) PCIDs() []string {
	ids := make([]string, 0, len(a.pcIDs))
	for id := range a.pcIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (a *MinuteAggregator) sortedBucketTimestamps() []int64 {
	bucketTSList := make([]int64, 0, len(a.buckets))
	for _, bucket := range a.buckets {
		bucketTSList = append(bucketTSList, bucket.bucketTimestampMs)
	}
	sort.Slice(bucketTSList, func(i, j int) bool { return bucketTSList[i] < bucketTSList[j] })
	return bucketTSList
}

func (a *MinuteAggregator) BuildMinuteMetrics() []model.MinuteMetric {
	bucketTSList := a.sortedBucketTimestamps()
	if len(bucketTSList) == 0 {
		return nil
	}

	results := make([]model.MinuteMetric, 0, len(bucketTSList))

	for _, ts := range bucketTSList {
		bucket := a.buckets[ts]
		if bucket == nil || len(bucket.byPCID) == 0 {
			continue
		}
		topPCID, delta, ok := pickTopPCID(bucket.byPCID)
		if !ok || delta == nil {
			continue
		}

		metric := buildMetricsFromDelta(topPCID, *delta, ts)
		results = append(results, metric)
	}

	return results
}

func (a *MinuteAggregator) BuildMinuteMetricsByPCID() map[string][]model.MinuteMetric {
	bucketTSList := a.sortedBucketTimestamps()
	if len(bucketTSList) == 0 {
		return nil
	}

	byPCID := make(map[string][]model.MinuteMetric)
	for _, ts := range bucketTSList {
		bucket := a.buckets[ts]
		if bucket == nil {
			continue
		}
		for pcid, delta := range bucket.byPCID {
			if delta == nil {
				continue
			}
			byPCID[pcid] = append(byPCID[pcid], buildMetricsFromDelta(pcid, *delta, ts))
		}
	}
	return byPCID
}

func (a *MinuteAggregator) BuildRoomMinuteMetrics() []model.MinuteMetric {
	bucketTSList := a.sortedBucketTimestamps()
	if len(bucketTSList) == 0 {
		return nil
	}

	results := make([]model.MinuteMetric, 0, len(bucketTSList))
	for _, ts := range bucketTSList {
		bucket := a.buckets[ts]
		if bucket == nil || len(bucket.byPCID) == 0 {
			continue
		}
		merged := mergeMinuteData(bucket.byPCID)
		results = append(results, buildMetricsFromDelta("room", merged, ts))
	}
	return results
}

func mergeMinuteData(byPCID map[string]*MinuteData) MinuteData {
	var merged MinuteData
	for _, d := range byPCID {
		if d == nil {
			continue
		}
		merged.sampleCount += d.sampleCount
		merged.inboundActiveSeconds += d.inboundActiveSeconds
		merged.outboundActiveSeconds += d.outboundActiveSeconds
		merged.packetsSent += d.packetsSent
		merged.packetsReceived += d.packetsReceived
		merged.packetsLost += d.packetsLost
		merged.bytesSent += d.bytesSent
		merged.bytesReceived += d.bytesReceived
		merged.jitterBufferDelay += d.jitterBufferDelay
		merged.jitterBufferEmittedCount += d.jitterBufferEmittedCount
		merged.concealedSamples += d.concealedSamples
		merged.silentConcealedSamples += d.silentConcealedSamples
		merged.concealmentEvents += d.concealmentEvents
		merged.totalSamplesReceived += d.totalSamplesReceived
		merged.totalAudioEnergy += d.totalAudioEnergy
		merged.sumJitter += d.sumJitter
		merged.jitterSamples += d.jitterSamples
		merged.sumAudioLevel += d.sumAudioLevel
		merged.audioLvlSamples += d.audioLvlSamples
		merged.mediaSumAudioLevel += d.mediaSumAudioLevel
		merged.mediaAudioLvlSamples += d.mediaAudioLvlSamples
		merged.sumRTTMs += d.sumRTTMs
		merged.rttSamples += d.rttSamples
		if d.maxRTTMs > merged.maxRTTMs {
			merged.maxRTTMs = d.maxRTTMs
		}
	}
	return merged
}

func (a *MinuteAggregator) Summarize(metrics []model.MinuteMetric) model.SessionSummary {
	summary := model.SessionSummary{
		DurationMinutes: len(metrics),
		TotalSnapshots:  a.snapshotCount,
		PCIDs:           a.PCIDs(),
	}
	if len(metrics) == 0 {
		return summary
	}

	start := metrics[0].MinuteTime
	end := metrics[len(metrics)-1].MinuteTime
	summary.StartTime = &start
	summary.EndTime = &end

	var sumInKbps, sumOutKbps, sumRTT, sumJitter, sumJBD, sumConceal, sumAudio, sumScore, sumMOS float64
	var rttCount, jitterCount, jbdCount, audioCount int

	for i, m := range metrics {
		summary.TotalPacketsReceived += m.PacketsReceived
		summary.TotalPacketsSent += m.PacketsSent
		summary.TotalPacketsLost += m.PacketsLost
		summary.TotalBytesReceived += m.BytesReceived
		summary.TotalBytesSent += m.BytesSent
		summary.TotalConcealmentEvents += m.ConcealmentEvents
		summary.TotalAudioEnergy += m.TotalAudioEnergy

		sumInKbps += m.InboundBitrateKbps
		sumOutKbps += m.OutboundBitrateKbps
		sumConceal += m.ActiveConcealmentRatePct
		sumScore += m.AverageScore
		sumMOS += m.MOS

		if m.RTTms > 0 {
			sumRTT += m.RTTms
			rttCount++
			if m.RTTms > summary.MaxRTTMs {
				summary.MaxRTTMs = m.RTTms
			}
		}
		if m.JitterMs > 0 {
			sumJitter += m.JitterMs
			jitterCount++
			if m.JitterMs > summary.MaxJitterMs {
				summary.MaxJitterMs = m.JitterMs
			}
		}
		if m.JitterBufferDelayMs > 0 {
			sumJBD += m.JitterBufferDelayMs
			jbdCount++
			if m.JitterBufferDelayMs > summary.MaxJitterBufferDelayMs {
				summary.MaxJitterBufferDelayMs = m.JitterBufferDelayMs
			}
		}
		if m.ActiveConcealmentRatePct > summary.MaxActiveConcealmentPct {
			summary.MaxActiveConcealmentPct = m.ActiveConcealmentRatePct
		}
		if m.AudioLevel > 0 {
			sumAudio += m.AudioLevel
			audioCount++
		}
		if i == 0 || m.MOS < summary.MinMOS {
			summary.MinMOS = m.MOS
			worst := m.MinuteTime
			summary.WorstMinute = &worst
		}
	}

	n := float64(len(metrics))
	summary.OverallPacketLossRatePct = round2(safeDiv(float64(summary.TotalPacketsLost), float64(summary.TotalPacketsReceived+summary.TotalPacketsLost)) * 100.0)
	summary.AvgInboundBitrateKbps = round2(sumInKbps / n)
	summary.AvgOutboundBitrateKbps = round2(sumOutKbps / n)
	summary.AvgRTTMs = round2(safeDiv(sumRTT, float64(rttCount)))
	summary.MaxRTTMs = round2(summary.MaxRTTMs)
	summary.AvgJitterMs = round2(safeDiv(sumJitter, float64(jitterCount)))
	summary.MaxJitterMs = round2(summary.MaxJitterMs)
	summary.AvgJitterBufferDelayMs = round2(safeDiv(sumJBD, float64(jbdCount)))
	summary.MaxJitterBufferDelayMs = round2(summary.MaxJitterBufferDelayMs)
	summary.AvgActiveConcealmentPct = round2(sumConceal / n)
	summary.MaxActiveConcealmentPct = round2(summary.MaxActiveConcealmentPct)
	summary.AvgAudioLevel = safeDiv(sumAudio, float64(audioCount))
	summary.AverageScore = round2(sumScore / n)
	summary.AverageMOS = round2(sumMOS / n)
	summary.MinMOS = round2(summary.MinMOS)
	return summary
}

func pickTopPCID(pcids map[string]*MinuteData) (string, *MinuteData, bool) {
	var (
		topPCID  string
		topDelta *MinuteData
	)
	for pcid, bucket := range pcids {
		if bucket == nil {
			continue
		}
		if topDelta == nil {
			topPCID = pcid
			topDelta = bucket
			continue
		}
		bucketTotalPkts := bucket.packetsReceived + bucket.packetsSent
		topTotalPkts := topDelta.packetsReceived + topDelta.packetsSent
		if bucketTotalPkts != topTotalPkts {
			if bucketTotalPkts > topTotalPkts {
				topPCID = pcid
				topDelta = bucket
			}
			continue
		}
		bucketTotalBytes := bucket.bytesReceived + bucket.bytesSent
		topTotalBytes := topDelta.bytesReceived + topDelta.bytesSent
		if bucketTotalBytes != topTotalBytes {
			if bucketTotalBytes > topTotalBytes {
				topPCID = pcid
				topDelta = bucket
			}
			continue
		}
		bucketActive := bucket.inboundActiveSeconds + bucket.outboundActiveSeconds
		topActive := topDelta.inboundActiveSeconds + topDelta.outboundActiveSeconds
		if bucketActive != topActive {
			if bucketActive > topActive {
				topPCID = pcid
				topDelta = bucket
			}
			continue
		}
		if pcid < topPCID {
			topPCID = pcid
			topDelta = bucket
		}
	}
	if topPCID == "" {
		return "", nil, false
	}
	return topPCID, topDelta, true
}
