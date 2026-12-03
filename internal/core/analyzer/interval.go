package analyzer

import (
	"math"
	"sort"
	"time"
	"webrtc-log-analyzer/internal/core/model"
)

// IntervalAnalyzer tính toán delta và chỉ số dẫn xuất cho từng cặp snapshot kề nhau theo từng PCID.
type IntervalAnalyzer interface {
	ProcessReport(report model.SnapshotReport) (model.IntervalMetric, bool)
	AddReport(report model.SnapshotReport)
	PCIDs() []string
	BuildPrimaryTimeline() []model.IntervalMetric
	BuildByPCID() map[string][]model.IntervalMetric
	PrimaryPCID() string
	BuildSummary(primaryPCID string) model.SessionSummary
	Summarize(timeline []model.IntervalMetric, primaryPCID string) model.SessionSummary
}

type streamKey struct {
	pcID       string
	streamType string
	ssrc       uint32
	id         string
}

type pcidStats struct {
	intervalCount int
	startTime     time.Time
	endTime       time.Time
	totalDuration float64
	pktsRecv      int64
	pktsSent      int64
	pktsLost      int64
	remoteLost    int64
	bytesRecv     int64
	bytesSent     int64
	concealed     int64
	silent        int64
	activeConc    int64
	events        int64
	totalSamples  int64
	inEnergy      float64
	outEnergy     float64
	jbDelay       float64
	jbEmitted     int64
	rtts          []float64
	jitters       []float64
	jbDelays      []float64
}

func (s *pcidStats) add(m model.IntervalMetric) {
	if s.intervalCount == 0 {
		s.startTime = m.PrevTimestamp
	}
	s.endTime = m.Timestamp
	s.intervalCount++
	s.totalDuration += m.DurationSec
	s.pktsRecv += m.DeltaPacketsReceived
	s.pktsSent += m.DeltaPacketsSent
	s.pktsLost += m.DeltaPacketsLost
	s.remoteLost += m.DeltaRemotePacketsLost
	s.bytesRecv += m.DeltaBytesReceived
	s.bytesSent += m.DeltaBytesSent
	s.concealed += m.DeltaConcealedSamples
	s.silent += m.DeltaSilentConcealedSamples
	s.activeConc += m.ActiveConcealedSamples
	s.events += m.DeltaConcealmentEvents
	s.totalSamples += m.DeltaTotalSamplesReceived
	s.inEnergy += m.InboundDeltaAudioEnergy
	s.outEnergy += m.OutboundDeltaAudioEnergy
	s.jbDelay += m.DeltaJitterBufferDelay
	s.jbEmitted += m.DeltaJitterBufferEmittedCount

	if m.AudioRTTMs > 0 {
		s.rtts = append(s.rtts, m.AudioRTTMs)
	}
	if m.DeltaPacketsReceived > 0 {
		s.jitters = append(s.jitters, m.JitterMs)
	}
	if m.DeltaJitterBufferEmittedCount > 0 {
		s.jbDelays = append(s.jbDelays, m.JitterBufferDelayMs)
	}
}

type intervalAnalyzer struct {
	prevStreams     map[streamKey]model.AudioStreamStats
	prevReportTS    map[string]int64
	intervalsByPCID map[string][]model.IntervalMetric
	statsByPCID     map[string]*pcidStats
	pcIDs           map[string]struct{}
	totalSnapshots  int
}

// NewIntervalAnalyzer khởi tạo bộ phân tích theo độ phân giải gốc của log.
func NewIntervalAnalyzer() IntervalAnalyzer {
	return &intervalAnalyzer{
		prevStreams:     make(map[streamKey]model.AudioStreamStats),
		prevReportTS:    make(map[string]int64),
		intervalsByPCID: make(map[string][]model.IntervalMetric),
		statsByPCID:     make(map[string]*pcidStats),
		pcIDs:           make(map[string]struct{}),
	}
}

// ProcessReport xử lý một snapshot và trả về IntervalMetric (trả false nếu là snapshot đầu tiên làm mốc nền).
// Dùng hàm này khi cần ghi stream theo từng lô mà không giữ toàn bộ timeline trong RAM.
func (a *intervalAnalyzer) ProcessReport(report model.SnapshotReport) (model.IntervalMetric, bool) {
	if report.Timestamp <= 0 || report.PCID == "" {
		return model.IntervalMetric{}, false
	}

	a.totalSnapshots++
	a.pcIDs[report.PCID] = struct{}{}

	prevTS, hasPrev := a.prevReportTS[report.PCID]
	if !hasPrev {
		a.prevReportTS[report.PCID] = report.Timestamp
		a.saveBaselineStreams(report)
		return model.IntervalMetric{}, false
	}

	durationSec := float64(report.Timestamp-prevTS) / 1000.0
	if durationSec <= 0 {
		return model.IntervalMetric{}, false
	}
	a.prevReportTS[report.PCID] = report.Timestamp

	metric := model.IntervalMetric{
		PCID:          report.PCID,
		PrevTimestamp: time.UnixMilli(prevTS),
		Timestamp:     time.UnixMilli(report.Timestamp),
		AudioRTTMs:    round2(report.AudioRTTMs),
	}

	a.applyInboundDeltas(report, &metric)
	a.applyOutboundDeltas(report, &metric)
	a.applyRemoteInboundDeltas(report, &metric)
	a.applyMediaSourceDeltas(report, &metric)
	finalizeIntervalMetrics(&metric, durationSec)

	st := a.statsByPCID[report.PCID]
	if st == nil {
		st = &pcidStats{}
		a.statsByPCID[report.PCID] = st
	}
	st.add(metric)

	return metric, true
}

// AddReport xử lý một snapshot và lưu kết quả nhịp đo vào bộ nhớ.
func (a *intervalAnalyzer) AddReport(report model.SnapshotReport) {
	metric, ok := a.ProcessReport(report)
	if ok {
		a.intervalsByPCID[report.PCID] = append(a.intervalsByPCID[report.PCID], metric)
	}
}

// PCIDs trả về danh sách PCID đã đọc được theo thứ tự chữ cái.
func (a *intervalAnalyzer) PCIDs() []string {
	ids := make([]string, 0, len(a.pcIDs))
	for id := range a.pcIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// BuildPrimaryTimeline trả về chuỗi nhịp đo đang giữ trong RAM của PCID hoạt động chính.
func (a *intervalAnalyzer) BuildPrimaryTimeline() []model.IntervalMetric {
	primaryPCID := a.PrimaryPCID()
	if primaryPCID == "" {
		return nil
	}
	return a.intervalsByPCID[primaryPCID]
}

// BuildByPCID trả về chuỗi nhịp đo đang giữ trong RAM tách riêng theo từng PCID.
func (a *intervalAnalyzer) BuildByPCID() map[string][]model.IntervalMetric {
	if len(a.intervalsByPCID) == 0 {
		return nil
	}
	out := make(map[string][]model.IntervalMetric, len(a.intervalsByPCID))
	for pcid, items := range a.intervalsByPCID {
		copied := make([]model.IntervalMetric, len(items))
		copy(copied, items)
		out[pcid] = copied
	}
	return out
}

// PrimaryPCID chọn PCID chính dựa theo số nhịp đo, tổng gói tin và tổng dung lượng.
func (a *intervalAnalyzer) PrimaryPCID() string {
	var bestPCID string
	var best *pcidStats

	for pcid, st := range a.statsByPCID {
		if best == nil {
			bestPCID, best = pcid, st
			continue
		}
		if st.intervalCount != best.intervalCount {
			if st.intervalCount > best.intervalCount {
				bestPCID, best = pcid, st
			}
			continue
		}
		pkts := st.pktsRecv + st.pktsSent
		bestPkts := best.pktsRecv + best.pktsSent
		if pkts != bestPkts {
			if pkts > bestPkts {
				bestPCID, best = pcid, st
			}
			continue
		}
		bytes := st.bytesRecv + st.bytesSent
		bestBytes := best.bytesRecv + best.bytesSent
		if bytes != bestBytes {
			if bytes > bestBytes {
				bestPCID, best = pcid, st
			}
			continue
		}
		if pcid < bestPCID {
			bestPCID, best = pcid, st
		}
	}

	if bestPCID == "" {
		ids := a.PCIDs()
		if len(ids) > 0 {
			return ids[0]
		}
	}
	return bestPCID
}

// BuildSummary tổng hợp SessionSummary từ thống kê streaming tích lũy của PCID chính.
func (a *intervalAnalyzer) BuildSummary(primaryPCID string) model.SessionSummary {
	summary := model.SessionSummary{
		TotalSnapshots: a.totalSnapshots,
		PCIDs:          a.PCIDs(),
		PrimaryPCID:    primaryPCID,
	}
	st := a.statsByPCID[primaryPCID]
	if st == nil || st.intervalCount == 0 {
		return summary
	}

	start := st.startTime
	end := st.endTime
	summary.TotalIntervals = st.intervalCount
	summary.StartTime = &start
	summary.EndTime = &end
	summary.TotalPacketsReceived = st.pktsRecv
	summary.TotalPacketsSent = st.pktsSent
	summary.TotalPacketsLost = st.pktsLost
	summary.TotalRemotePacketsLost = st.remoteLost
	summary.TotalBytesReceived = st.bytesRecv
	summary.TotalBytesSent = st.bytesSent
	summary.TotalConcealedSamples = st.concealed
	summary.TotalSilentConcealedSamples = st.silent
	summary.TotalActiveConcealedSamples = st.activeConc
	summary.TotalConcealmentEvents = st.events
	summary.TotalSamplesReceived = st.totalSamples
	summary.InboundTotalAudioEnergy = st.inEnergy
	summary.OutboundTotalAudioEnergy = st.outEnergy

	summary.AvgIntervalSec = round3(safeDiv(st.totalDuration, float64(st.intervalCount)))
	summary.OverallPacketLossRatePct = round2(safeDiv(float64(st.pktsLost), float64(st.pktsRecv+st.pktsLost)) * 100.0)
	summary.AvgInboundBitrateKbps = round2(safeDiv(float64(st.bytesRecv)*8.0, st.totalDuration*1000.0))
	summary.AvgOutboundBitrateKbps = round2(safeDiv(float64(st.bytesSent)*8.0, st.totalDuration*1000.0))
	summary.OverallActiveConcealmentPct = round2(clamp(safeDiv(float64(st.activeConc), float64(st.totalSamples))*100.0, 0.0, 100.0))

	summary.AvgRTTMs = round2(sliceAvg(st.rtts))
	summary.MaxRTTMs = round2(sliceMax(st.rtts))
	summary.P95RTTMs = round2(slicePercentile(st.rtts, 95))

	summary.AvgJitterMs = round2(sliceAvg(st.jitters))
	summary.MaxJitterMs = round2(sliceMax(st.jitters))
	summary.P95JitterMs = round2(slicePercentile(st.jitters, 95))

	summary.AvgJitterBufferDelayMs = round2(safeDiv(st.jbDelay, float64(st.jbEmitted)) * 1000.0)
	summary.MaxJitterBufferDelayMs = round2(sliceMax(st.jbDelays))
	return summary
}

// Summarize tổng hợp toàn bộ chỉ số thô/delta trên timeline đã cho.
func (a *intervalAnalyzer) Summarize(timeline []model.IntervalMetric, primaryPCID string) model.SessionSummary {
	if st := a.statsByPCID[primaryPCID]; st != nil && st.intervalCount == len(timeline) {
		return a.BuildSummary(primaryPCID)
	}

	tmp := &pcidStats{}
	for _, m := range timeline {
		tmp.add(m)
	}
	a.statsByPCID[primaryPCID] = tmp
	return a.BuildSummary(primaryPCID)
}

func (a *intervalAnalyzer) saveBaselineStreams(report model.SnapshotReport) {
	for _, s := range report.InboundStreams {
		a.prevStreams[makeStreamKey(report.PCID, s)] = s
	}
	for _, s := range report.OutboundStreams {
		a.prevStreams[makeStreamKey(report.PCID, s)] = s
	}
	for _, s := range report.RemoteInboundStreams {
		a.prevStreams[makeStreamKey(report.PCID, s)] = s
	}
	for _, s := range report.MediaSources {
		a.prevStreams[makeStreamKey(report.PCID, s)] = s
	}
}

func (a *intervalAnalyzer) takePrevStream(pcID string, curr model.AudioStreamStats) (model.AudioStreamStats, bool) {
	key := makeStreamKey(pcID, curr)
	prev, exists := a.prevStreams[key]
	a.prevStreams[key] = curr
	return prev, exists
}

func (a *intervalAnalyzer) applyInboundDeltas(report model.SnapshotReport, metric *model.IntervalMetric) {
	var weightedJitterSum float64
	var jitterWeight int64
	var plainJitterSum float64
	var plainJitterCount int

	for _, curr := range report.InboundStreams {
		prev, exists := a.takePrevStream(report.PCID, curr)

		var (
			dPktsRecv     int64
			dPktsLost     int64
			dBytesRecv    int64
			dJBDelay      float64
			dJBEmitted    int64
			dConcealed    int64
			dSilent       int64
			dEvents       int64
			dTotalSamples int64
			dEnergy       float64
		)

		if !exists {
			dPktsRecv = curr.PacketsReceived
			dPktsLost = curr.PacketsLost
			dBytesRecv = curr.BytesReceived
			dJBDelay = curr.JitterBufferDelay
			dJBEmitted = curr.JitterBufferEmittedCount
			dConcealed = curr.ConcealedSamples
			dSilent = curr.SilentConcealedSamples
			dEvents = curr.ConcealmentEvents
			dTotalSamples = curr.TotalSamplesReceived
			dEnergy = curr.TotalAudioEnergy
		} else {
			dPktsRecv = calcDeltaInt64(curr.PacketsReceived, prev.PacketsReceived)
			dPktsLost = calcDeltaInt64(curr.PacketsLost, prev.PacketsLost)
			dBytesRecv = calcDeltaInt64(curr.BytesReceived, prev.BytesReceived)
			dJBDelay = calcDeltaF64(curr.JitterBufferDelay, prev.JitterBufferDelay)
			dJBEmitted = calcDeltaInt64(curr.JitterBufferEmittedCount, prev.JitterBufferEmittedCount)
			dConcealed = calcDeltaInt64(curr.ConcealedSamples, prev.ConcealedSamples)
			dSilent = calcDeltaInt64(curr.SilentConcealedSamples, prev.SilentConcealedSamples)
			dEvents = calcDeltaInt64(curr.ConcealmentEvents, prev.ConcealmentEvents)
			dTotalSamples = calcDeltaInt64(curr.TotalSamplesReceived, prev.TotalSamplesReceived)
			dEnergy = calcDeltaF64(curr.TotalAudioEnergy, prev.TotalAudioEnergy)
		}

		// Bỏ qua các stream đứng yên chỉ phát bù im lặng để không làm loãng tỷ lệ lỗi của stream đang hoạt động.
		activeConcealed := maxInt64(0, dConcealed-dSilent)
		if dPktsRecv == 0 && dBytesRecv == 0 && dPktsLost == 0 && activeConcealed == 0 {
			continue
		}

		metric.DeltaPacketsReceived += dPktsRecv
		metric.DeltaPacketsLost += dPktsLost
		metric.DeltaBytesReceived += dBytesRecv
		metric.DeltaJitterBufferDelay += dJBDelay
		metric.DeltaJitterBufferEmittedCount += dJBEmitted
		metric.DeltaConcealedSamples += dConcealed
		metric.DeltaSilentConcealedSamples += dSilent
		metric.DeltaConcealmentEvents += dEvents
		metric.DeltaTotalSamplesReceived += dTotalSamples
		metric.InboundDeltaAudioEnergy += dEnergy

		if dPktsRecv > 0 {
			weightedJitterSum += curr.Jitter * float64(dPktsRecv)
			jitterWeight += dPktsRecv
		} else {
			plainJitterSum += curr.Jitter
			plainJitterCount++
		}

		if curr.AudioLevel > metric.InboundAudioLevel {
			metric.InboundAudioLevel = curr.AudioLevel
		}
	}

	if jitterWeight > 0 {
		metric.JitterMs = round2((weightedJitterSum / float64(jitterWeight)) * 1000.0)
	} else if plainJitterCount > 0 {
		metric.JitterMs = round2((plainJitterSum / float64(plainJitterCount)) * 1000.0)
	}
}

func (a *intervalAnalyzer) applyOutboundDeltas(report model.SnapshotReport, metric *model.IntervalMetric) {
	for _, curr := range report.OutboundStreams {
		prev, exists := a.takePrevStream(report.PCID, curr)

		var dPktsSent, dBytesSent int64
		if !exists {
			dPktsSent = curr.PacketsSent
			dBytesSent = curr.BytesSent
		} else {
			dPktsSent = calcDeltaInt64(curr.PacketsSent, prev.PacketsSent)
			dBytesSent = calcDeltaInt64(curr.BytesSent, prev.BytesSent)
		}

		metric.DeltaPacketsSent += dPktsSent
		metric.DeltaBytesSent += dBytesSent
	}
}

func (a *intervalAnalyzer) applyRemoteInboundDeltas(report model.SnapshotReport, metric *model.IntervalMetric) {
	var sumJitter float64
	var jitterCount int

	for _, curr := range report.RemoteInboundStreams {
		prev, exists := a.takePrevStream(report.PCID, curr)

		var dLost int64
		if !exists {
			dLost = curr.PacketsLost
		} else {
			dLost = calcDeltaInt64(curr.PacketsLost, prev.PacketsLost)
		}
		metric.DeltaRemotePacketsLost += dLost

		if curr.Jitter > 0 || len(report.OutboundStreams) > 0 {
			sumJitter += curr.Jitter
			jitterCount++
		}
	}

	if jitterCount > 0 {
		metric.RemoteJitterMs = round2((sumJitter / float64(jitterCount)) * 1000.0)
	}
}

func (a *intervalAnalyzer) applyMediaSourceDeltas(report model.SnapshotReport, metric *model.IntervalMetric) {
	for _, curr := range report.MediaSources {
		prev, exists := a.takePrevStream(report.PCID, curr)

		var dEnergy float64
		if !exists {
			dEnergy = curr.TotalAudioEnergy
		} else {
			dEnergy = calcDeltaF64(curr.TotalAudioEnergy, prev.TotalAudioEnergy)
		}

		metric.OutboundDeltaAudioEnergy += dEnergy
		if curr.AudioLevel > metric.OutboundAudioLevel {
			metric.OutboundAudioLevel = curr.AudioLevel
		}
	}
}

func finalizeIntervalMetrics(metric *model.IntervalMetric, durationSec float64) {
	metric.DurationSec = round3(durationSec)
	metric.AudioLevel = math.Max(metric.InboundAudioLevel, metric.OutboundAudioLevel)

	metric.PacketLossRatePct = round2(safeDiv(float64(metric.DeltaPacketsLost), float64(metric.DeltaPacketsReceived+metric.DeltaPacketsLost)) * 100.0)
	metric.InboundPacketRate = round2(safeDiv(float64(metric.DeltaPacketsReceived), durationSec))
	metric.OutboundPacketRate = round2(safeDiv(float64(metric.DeltaPacketsSent), durationSec))
	metric.InboundBitrateKbps = round2(safeDiv(float64(metric.DeltaBytesReceived)*8.0, durationSec*1000.0))
	metric.OutboundBitrateKbps = round2(safeDiv(float64(metric.DeltaBytesSent)*8.0, durationSec*1000.0))
	metric.JitterBufferDelayMs = round2(safeDiv(metric.DeltaJitterBufferDelay, float64(metric.DeltaJitterBufferEmittedCount)) * 1000.0)

	metric.ActiveConcealedSamples = maxInt64(0, metric.DeltaConcealedSamples-metric.DeltaSilentConcealedSamples)
	metric.ActiveConcealmentRatePct = round2(clamp(safeDiv(float64(metric.ActiveConcealedSamples), float64(metric.DeltaTotalSamplesReceived))*100.0, 0.0, 100.0))

	metric.InboundAvgAudioEnergy = safeDiv(metric.InboundDeltaAudioEnergy, durationSec)
	metric.OutboundAvgAudioEnergy = safeDiv(metric.OutboundDeltaAudioEnergy, durationSec)
}

func makeStreamKey(pcID string, stream model.AudioStreamStats) streamKey {
	key := streamKey{
		pcID:       pcID,
		streamType: stream.Type,
		ssrc:       stream.SSRC,
	}
	if stream.SSRC == 0 {
		key.id = stream.ID
	}
	return key
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func safeDiv(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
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

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

func sliceAvg(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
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

// calcDeltaF64 tính phần tăng thêm của bộ đếm float64; nếu bộ đếm bị reset thì lấy giá trị hiện tại.
func calcDeltaF64(curr, prev float64) float64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}

// calcDeltaInt64 tính phần tăng thêm của bộ đếm int64; nếu bộ đếm bị reset thì lấy giá trị hiện tại.
func calcDeltaInt64(curr, prev int64) int64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}
