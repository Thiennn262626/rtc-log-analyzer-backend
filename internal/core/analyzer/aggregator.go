package analyzer

import (
	"math"
	"sort"
	"webrtc-log-analyzer/internal/core/model"
)

// 48kHz Opus clock rate.
const opusSampleRate = 48000

const (
	degradedRTTThresholdMs      = 250.0
	degradedJitterThresholdMs   = 30.0
	degradedLossThresholdPct    = 2.0
	degradedMOSThreshold        = 3.5
)

// Aggregator groups SnapshotReports into 1-minute buckets, computes stream deltas, and produces timelines/summaries.
type Aggregator interface {
	AddReport(report model.SnapshotReport)
	SnapshotCount() int
	PCIDs() []string
	BuildMinuteMetrics() []model.MinuteMetric
	BuildMinuteMetricsByPCID() map[string][]model.MinuteMetric
	BuildRoomMinuteMetrics() []model.MinuteMetric
	Summarize(metrics []model.MinuteMetric) model.SessionSummary
}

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
	packetsSent                    int64
	packetsReceived                int64
	packetsLost                    int64
	packetsDiscarded               int64
	remotePacketsLost              int64
	bytesSent                      int64
	bytesReceived                  int64
	jitterBufferDelay              float64
	jitterBufferEmittedCount       int64
	insertedSamplesForDeceleration int64
	removedSamplesForAcceleration  int64
	concealedSamples               int64
	silentConcealedSamples         int64
	concealmentEvents              int64
	totalSamplesReceived           int64
	totalAudioEnergy               float64

	// Gauges for averaging within the minute
	sumJitter             float64
	jitterSamples         int
	sumRemoteJitter       float64
	remoteJitterSamples   int
	sumRemoteFractionLost float64
	remoteFractionSamples int
	sumAudioLevel         float64
	audioLvlSamples       int
	mediaSumAudioLevel    float64
	mediaAudioLvlSamples  int
	sumRTTMs              float64
	rttSamples            int
	maxRTTMs              float64

	// Per-snapshot samples for tail / distribution & degradation metrics
	rtts             []float64
	jitters          []float64
	intervalLossPcts []float64
	intervalMOSs     []float64
	degradedSeconds  float64
}

type snapshotInboundSummary struct {
	activeSeconds float64
	jitterMs      float64
	hasJitter     bool
	lossPct       float64
	hasLoss       bool
}

type minuteAggregator struct {
	scorer       Scorer
	prevStreams  map[streamKey]streamState
	prevReportTS map[string]int64
	buckets      map[int64]*MinuteBucket
	pcIDs        map[string]struct{}

	snapshotCount int
	firstTS       int64
	lastTS        int64
}

// NewMinuteAggregator creates a MinuteAggregator using the default Scorer.
func NewMinuteAggregator() Aggregator {
	return NewMinuteAggregatorWithScorer(NewScorer())
}

// NewMinuteAggregatorWithScorer creates a MinuteAggregator with a custom Scorer implementation.
func NewMinuteAggregatorWithScorer(scorer Scorer) Aggregator {
	if scorer == nil {
		scorer = NewScorer()
	}
	return &minuteAggregator{
		scorer:       scorer,
		prevStreams:  make(map[streamKey]streamState),
		prevReportTS: make(map[string]int64),
		pcIDs:        make(map[string]struct{}),
		buckets:      make(map[int64]*MinuteBucket),
	}
}

func (a *minuteAggregator) AddReport(report model.SnapshotReport) {
	if report.Timestamp <= 0 || report.PCID == "" {
		return
	}

	a.updateMeta(report)
	delta := a.getOrCreateMinuteData(report.Timestamp, report.PCID)
	delta.sampleCount++

	if report.AudioRTTMs > 0 {
		delta.sumRTTMs += report.AudioRTTMs
		delta.rttSamples++
		delta.rtts = append(delta.rtts, report.AudioRTTMs)
		if delta.maxRTTMs < report.AudioRTTMs {
			delta.maxRTTMs = report.AudioRTTMs
		}
	}

	inSummary := a.accumulateInbound(report, delta)
	outSec := a.accumulateOutbound(report, delta)
	a.accumulateRemoteInbound(report, delta)
	a.accumulateMediaSources(report, delta)

	snapDurationSec := math.Max(inSummary.activeSeconds, outSec)
	if snapDurationSec <= 0 {
		if prevTS, ok := a.prevReportTS[report.PCID]; ok && report.Timestamp > prevTS {
			snapDurationSec = math.Min(60.0, float64(report.Timestamp-prevTS)/1000.0)
		}
	}
	a.prevReportTS[report.PCID] = report.Timestamp

	if report.AudioRTTMs > 0 || inSummary.hasJitter || inSummary.hasLoss {
		snapMOS := a.scorer.CalculateMOS(report.AudioRTTMs, inSummary.jitterMs, inSummary.lossPct)
		delta.intervalMOSs = append(delta.intervalMOSs, snapMOS)

		isDegraded := report.AudioRTTMs > degradedRTTThresholdMs ||
			inSummary.jitterMs > degradedJitterThresholdMs ||
			inSummary.lossPct > degradedLossThresholdPct ||
			snapMOS < degradedMOSThreshold
		if isDegraded && snapDurationSec > 0 {
			delta.degradedSeconds += snapDurationSec
		}
	}
}

func (a *minuteAggregator) SnapshotCount() int {
	return a.snapshotCount
}

func (a *minuteAggregator) PCIDs() []string {
	ids := make([]string, 0, len(a.pcIDs))
	for id := range a.pcIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (a *minuteAggregator) BuildMinuteMetrics() []model.MinuteMetric {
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
		results = append(results, a.scorer.ScoreMinute(topPCID, *delta, ts))
	}
	return results
}

func (a *minuteAggregator) BuildMinuteMetricsByPCID() map[string][]model.MinuteMetric {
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
			byPCID[pcid] = append(byPCID[pcid], a.scorer.ScoreMinute(pcid, *delta, ts))
		}
	}
	return byPCID
}

func (a *minuteAggregator) BuildRoomMinuteMetrics() []model.MinuteMetric {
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
		results = append(results, a.scorer.ScoreMinute("room", merged, ts))
	}
	return results
}

func (a *minuteAggregator) Summarize(metrics []model.MinuteMetric) model.SessionSummary {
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
	var sumRemoteJitter, sumRemoteFrac float64
	var rttCount, jitterCount, jbdCount, audioCount, remoteJitterCount, remoteFracCount int

	for i, m := range metrics {
		summary.TotalPacketsReceived += m.PacketsReceived
		summary.TotalPacketsSent += m.PacketsSent
		summary.TotalPacketsLost += m.PacketsLost
		summary.TotalPacketsDiscarded += m.PacketsDiscarded
		summary.TotalRemotePacketsLost += m.RemotePacketsLost
		summary.TotalBytesReceived += m.BytesReceived
		summary.TotalBytesSent += m.BytesSent
		summary.TotalInsertedSamplesForDeceleration += m.InsertedSamplesForDeceleration
		summary.TotalRemovedSamplesForAcceleration += m.RemovedSamplesForAcceleration
		summary.TotalConcealmentEvents += m.ConcealmentEvents
		summary.TotalDegradedSeconds += m.DegradedSeconds
		summary.TotalAudioEnergy += m.TotalAudioEnergy

		sumInKbps += m.InboundBitrateKbps
		sumOutKbps += m.OutboundBitrateKbps
		sumConceal += m.ActiveConcealmentRatePct
		sumScore += m.AverageScore
		sumMOS += m.MOS

		if m.RTTms > 0 {
			sumRTT += m.RTTms
			rttCount++
		}
		if m.MaxRTTMs > summary.MaxRTTMs {
			summary.MaxRTTMs = m.MaxRTTMs
		}
		if m.P95RTTMs > summary.MaxP95RTTMs {
			summary.MaxP95RTTMs = m.P95RTTMs
		}
		if m.JitterMs > 0 {
			sumJitter += m.JitterMs
			jitterCount++
		}
		if m.MaxJitterMs > summary.MaxJitterMs {
			summary.MaxJitterMs = m.MaxJitterMs
		}
		if m.RemoteJitterMs > 0 {
			sumRemoteJitter += m.RemoteJitterMs
			remoteJitterCount++
		}
		if m.RemoteFractionLostPct > 0 {
			sumRemoteFrac += m.RemoteFractionLostPct
			remoteFracCount++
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
		if i == 0 || m.MinMOS < summary.MinMOS {
			summary.MinMOS = m.MinMOS
			worst := m.MinuteTime
			summary.WorstMinute = &worst
		}
	}

	n := float64(len(metrics))
	summary.OverallPacketLossRatePct = round2(safeDiv(float64(summary.TotalPacketsLost), float64(summary.TotalPacketsReceived+summary.TotalPacketsLost)) * 100.0)
	summary.AvgRemoteJitterMs = round2(safeDiv(sumRemoteJitter, float64(remoteJitterCount)))
	summary.AvgRemoteFractionLostPct = round2(safeDiv(sumRemoteFrac, float64(remoteFracCount)))
	summary.AvgInboundBitrateKbps = round2(sumInKbps / n)
	summary.AvgOutboundBitrateKbps = round2(sumOutKbps / n)
	summary.AvgRTTMs = round2(safeDiv(sumRTT, float64(rttCount)))
	summary.MaxRTTMs = round2(summary.MaxRTTMs)
	summary.MaxP95RTTMs = round2(summary.MaxP95RTTMs)
	summary.AvgJitterMs = round2(safeDiv(sumJitter, float64(jitterCount)))
	summary.MaxJitterMs = round2(summary.MaxJitterMs)
	summary.AvgJitterBufferDelayMs = round2(safeDiv(sumJBD, float64(jbdCount)))
	summary.MaxJitterBufferDelayMs = round2(summary.MaxJitterBufferDelayMs)
	summary.AvgActiveConcealmentPct = round2(sumConceal / n)
	summary.MaxActiveConcealmentPct = round2(summary.MaxActiveConcealmentPct)
	summary.TotalDegradedSeconds = round2(summary.TotalDegradedSeconds)
	summary.AvgAudioLevel = safeDiv(sumAudio, float64(audioCount))
	summary.AverageScore = round2(sumScore / n)
	summary.AverageMOS = round2(sumMOS / n)
	summary.MinMOS = round2(summary.MinMOS)
	return summary
}

func (a *minuteAggregator) updateMeta(report model.SnapshotReport) {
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
	a.snapshotCount++
	if report.PCID != "" {
		a.pcIDs[report.PCID] = struct{}{}
	}
}

func (a *minuteAggregator) getOrCreateMinuteData(ts int64, pcid string) *MinuteData {
	bucketTS := (ts / 60000) * 60000
	currBucket, ok := a.buckets[bucketTS]
	if !ok {
		currBucket = &MinuteBucket{
			bucketTimestampMs: bucketTS,
			byPCID:            make(map[string]*MinuteData),
		}
		a.buckets[bucketTS] = currBucket
	}

	delta, ok := currBucket.byPCID[pcid]
	if !ok {
		delta = &MinuteData{}
		currBucket.byPCID[pcid] = delta
	}
	return delta
}

func (a *minuteAggregator) accumulateInbound(report model.SnapshotReport, delta *MinuteData) snapshotInboundSummary {
	var summary snapshotInboundSummary
	var snapPktsRecv, snapPktsLost int64
	var snapSumJitter float64
	var snapJitterCount int

	for _, curr := range report.InboundStreams {
		key := makeStreamKey(report.PCID, curr)
		prevState, exists := a.prevStreams[key]

		var (
			dPacketsLost              int64
			dPacketsReceived          int64
			dPacketsDiscarded         int64
			dBytesReceived            int64
			dJitterBufferDelay        float64
			dJitterBufferEmittedCount int64
			dInsertedDecel            int64
			dRemovedAccel             int64
			dConcealedSamples         int64
			dSilentConcealedSamples   int64
			dConcealmentEvents        int64
			dTotalSamplesReceived     int64
			dTotalAudioEnergy         float64
			intervalSecs              float64
		)

		if !exists {
			dPacketsReceived = curr.PacketsReceived
			dPacketsLost = curr.PacketsLost
			dPacketsDiscarded = curr.PacketsDiscarded
			dBytesReceived = curr.BytesReceived
			dJitterBufferDelay = curr.JitterBufferDelay
			dJitterBufferEmittedCount = curr.JitterBufferEmittedCount
			dInsertedDecel = curr.InsertedSamplesForDeceleration
			dRemovedAccel = curr.RemovedSamplesForAcceleration
			dConcealedSamples = curr.ConcealedSamples
			dSilentConcealedSamples = curr.SilentConcealedSamples
			dConcealmentEvents = curr.ConcealmentEvents
			dTotalSamplesReceived = curr.TotalSamplesReceived
			dTotalAudioEnergy = curr.TotalAudioEnergy

			sampleSecs := float64(dTotalSamplesReceived) / opusSampleRate
			packetSecs := float64(dPacketsReceived) * 0.02
			intervalSecs = math.Min(60.0, math.Max(sampleSecs, packetSecs))
		} else {
			dPacketsReceived = calcDeltaInt64(curr.PacketsReceived, prevState.lastStats.PacketsReceived)
			dPacketsLost = calcDeltaInt64(curr.PacketsLost, prevState.lastStats.PacketsLost)
			dPacketsDiscarded = calcDeltaInt64(curr.PacketsDiscarded, prevState.lastStats.PacketsDiscarded)
			dBytesReceived = calcDeltaInt64(curr.BytesReceived, prevState.lastStats.BytesReceived)
			dJitterBufferDelay = calcDeltaF64(curr.JitterBufferDelay, prevState.lastStats.JitterBufferDelay)
			dJitterBufferEmittedCount = calcDeltaInt64(curr.JitterBufferEmittedCount, prevState.lastStats.JitterBufferEmittedCount)
			dInsertedDecel = calcDeltaInt64(curr.InsertedSamplesForDeceleration, prevState.lastStats.InsertedSamplesForDeceleration)
			dRemovedAccel = calcDeltaInt64(curr.RemovedSamplesForAcceleration, prevState.lastStats.RemovedSamplesForAcceleration)
			dConcealedSamples = calcDeltaInt64(curr.ConcealedSamples, prevState.lastStats.ConcealedSamples)
			dSilentConcealedSamples = calcDeltaInt64(curr.SilentConcealedSamples, prevState.lastStats.SilentConcealedSamples)
			dConcealmentEvents = calcDeltaInt64(curr.ConcealmentEvents, prevState.lastStats.ConcealmentEvents)
			dTotalSamplesReceived = calcDeltaInt64(curr.TotalSamplesReceived, prevState.lastStats.TotalSamplesReceived)
			dTotalAudioEnergy = calcDeltaF64(curr.TotalAudioEnergy, prevState.lastStats.TotalAudioEnergy)

			if report.Timestamp > prevState.lastTS {
				intervalSecs = float64(report.Timestamp-prevState.lastTS) / 1000.0
			}
		}

		delta.packetsReceived += dPacketsReceived
		delta.packetsLost += dPacketsLost
		delta.packetsDiscarded += dPacketsDiscarded
		delta.bytesReceived += dBytesReceived
		delta.jitterBufferDelay += dJitterBufferDelay
		delta.jitterBufferEmittedCount += dJitterBufferEmittedCount
		delta.insertedSamplesForDeceleration += dInsertedDecel
		delta.removedSamplesForAcceleration += dRemovedAccel
		delta.concealedSamples += dConcealedSamples
		delta.silentConcealedSamples += dSilentConcealedSamples
		delta.concealmentEvents += dConcealmentEvents
		delta.totalSamplesReceived += dTotalSamplesReceived
		delta.totalAudioEnergy += dTotalAudioEnergy

		snapPktsRecv += dPacketsReceived
		snapPktsLost += dPacketsLost

		if intervalSecs > summary.activeSeconds && (dPacketsReceived > 0 || dBytesReceived > 0) {
			summary.activeSeconds = intervalSecs
		}
		if dPacketsReceived > 0 {
			delta.sumJitter += curr.Jitter
			delta.jitterSamples++
			snapSumJitter += curr.Jitter
			snapJitterCount++
			if curr.AudioLevel > 0 {
				delta.sumAudioLevel += curr.AudioLevel
				delta.audioLvlSamples++
			}
		}

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}

	delta.inboundActiveSeconds += summary.activeSeconds

	if snapJitterCount > 0 {
		summary.jitterMs = (snapSumJitter / float64(snapJitterCount)) * 1000.0
		summary.hasJitter = true
		delta.jitters = append(delta.jitters, summary.jitterMs)
	}
	if snapPktsRecv+snapPktsLost > 0 {
		summary.lossPct = (float64(snapPktsLost) / float64(snapPktsRecv+snapPktsLost)) * 100.0
		summary.hasLoss = true
		delta.intervalLossPcts = append(delta.intervalLossPcts, summary.lossPct)
	}

	return summary
}

func (a *minuteAggregator) accumulateOutbound(report model.SnapshotReport, delta *MinuteData) float64 {
	var snapOutboundSec float64
	for _, curr := range report.OutboundStreams {
		key := makeStreamKey(report.PCID, curr)
		prevState, exists := a.prevStreams[key]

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

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}
	delta.outboundActiveSeconds += snapOutboundSec
	return snapOutboundSec
}

func (a *minuteAggregator) accumulateRemoteInbound(report model.SnapshotReport, delta *MinuteData) {
	for _, curr := range report.RemoteInboundStreams {
		key := makeStreamKey(report.PCID, curr)
		prevState, exists := a.prevStreams[key]

		var dRemoteLost int64
		if !exists {
			if curr.PacketsLost > 0 {
				dRemoteLost = curr.PacketsLost
			}
		} else {
			dRemoteLost = calcDeltaInt64(curr.PacketsLost, prevState.lastStats.PacketsLost)
		}
		delta.remotePacketsLost += dRemoteLost

		if curr.Jitter > 0 || len(report.OutboundStreams) > 0 {
			delta.sumRemoteJitter += curr.Jitter
			delta.remoteJitterSamples++
		}
		delta.sumRemoteFractionLost += curr.FractionLost
		delta.remoteFractionSamples++

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}
}

func (a *minuteAggregator) accumulateMediaSources(report model.SnapshotReport, delta *MinuteData) {
	for _, curr := range report.MediaSources {
		key := streamKey{pcID: report.PCID, streamType: curr.Type, id: curr.ID}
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

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}
}

func (a *minuteAggregator) sortedBucketTimestamps() []int64 {
	bucketTSList := make([]int64, 0, len(a.buckets))
	for _, bucket := range a.buckets {
		bucketTSList = append(bucketTSList, bucket.bucketTimestampMs)
	}
	sort.Slice(bucketTSList, func(i, j int) bool { return bucketTSList[i] < bucketTSList[j] })
	return bucketTSList
}

func makeStreamKey(pcid string, stream model.AudioStreamStats) streamKey {
	key := streamKey{
		pcID:       pcid,
		streamType: stream.Type,
		ssrc:       stream.SSRC,
	}
	if stream.SSRC == 0 {
		key.id = stream.ID
	}
	return key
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
		merged.packetsDiscarded += d.packetsDiscarded
		merged.remotePacketsLost += d.remotePacketsLost
		merged.bytesSent += d.bytesSent
		merged.bytesReceived += d.bytesReceived
		merged.jitterBufferDelay += d.jitterBufferDelay
		merged.jitterBufferEmittedCount += d.jitterBufferEmittedCount
		merged.insertedSamplesForDeceleration += d.insertedSamplesForDeceleration
		merged.removedSamplesForAcceleration += d.removedSamplesForAcceleration
		merged.concealedSamples += d.concealedSamples
		merged.silentConcealedSamples += d.silentConcealedSamples
		merged.concealmentEvents += d.concealmentEvents
		merged.totalSamplesReceived += d.totalSamplesReceived
		merged.totalAudioEnergy += d.totalAudioEnergy
		merged.sumJitter += d.sumJitter
		merged.jitterSamples += d.jitterSamples
		merged.sumRemoteJitter += d.sumRemoteJitter
		merged.remoteJitterSamples += d.remoteJitterSamples
		merged.sumRemoteFractionLost += d.sumRemoteFractionLost
		merged.remoteFractionSamples += d.remoteFractionSamples
		merged.sumAudioLevel += d.sumAudioLevel
		merged.audioLvlSamples += d.audioLvlSamples
		merged.mediaSumAudioLevel += d.mediaSumAudioLevel
		merged.mediaAudioLvlSamples += d.mediaAudioLvlSamples
		merged.sumRTTMs += d.sumRTTMs
		merged.rttSamples += d.rttSamples
		if d.maxRTTMs > merged.maxRTTMs {
			merged.maxRTTMs = d.maxRTTMs
		}
		merged.rtts = append(merged.rtts, d.rtts...)
		merged.jitters = append(merged.jitters, d.jitters...)
		merged.intervalLossPcts = append(merged.intervalLossPcts, d.intervalLossPcts...)
		merged.intervalMOSs = append(merged.intervalMOSs, d.intervalMOSs...)
		merged.degradedSeconds += d.degradedSeconds
	}
	return merged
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
