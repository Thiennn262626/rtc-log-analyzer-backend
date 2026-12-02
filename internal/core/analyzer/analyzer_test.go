package analyzer

import (
	"context"
	"math"
	"strings"
	"testing"
)

func TestDeltaHelpersZeroAndReset(t *testing.T) {
	if got := calcDeltaInt64(100, 100); got != 0 {
		t.Fatalf("kỳ vọng 0 khi int64 không đổi, nhận %d", got)
	}
	if got := calcDeltaInt64(150, 100); got != 50 {
		t.Fatalf("kỳ vọng 50, nhận %d", got)
	}
	if got := calcDeltaInt64(20, 100); got != 20 {
		t.Fatalf("kỳ vọng giá trị reset 20, nhận %d", got)
	}

	if got := calcDeltaF64(1.25, 1.25); got != 0 {
		t.Fatalf("kỳ vọng 0 khi float64 không đổi, nhận %v", got)
	}
	if got := calcDeltaF64(2.5, 1.25); math.Abs(got-1.25) > 1e-9 {
		t.Fatalf("kỳ vọng 1.25, nhận %v", got)
	}
}

func TestBaselineAndPerIntervalResolution(t *testing.T) {
	// Snapshot 1 là mốc nền (có sẵn bộ đếm lớn từ trước khi ghi log), không được tính thành 1 nhịp.
	// Snapshot 2 (sau 3s): bình thường.
	// Snapshot 3 (sau 3s): giật lag nặng (20% mất gói, RTT 500ms, Jitter 45ms, 10% bù âm chủ động).
	// Snapshot 4 (sau 10s): nhịp 10s để kiểm tra độ phân giải động.
	input := strings.Join([]string{
		`{"pcId":"pc-1","ts":1794276900000,"stats":[` +
			`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":5000,"packetsLost":10,"bytesReceived":400000,"jitter":0.004,"jitterBufferDelay":10000,"jitterBufferEmittedCount":200000,"concealedSamples":100000,"silentConcealedSamples":90000,"concealmentEvents":5,"totalSamplesReceived":500000,"audioLevel":0.02,"totalAudioEnergy":1.0},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":4000,"bytesSent":320000},` +
			`{"id":"SA1","type":"media-source","kind":"audio","audioLevel":0.04,"totalAudioEnergy":0.5}` +
			`]}`,
		`{"pcId":"pc-1","ts":1794276903000,"stats":[` +
			`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":5150,"packetsLost":10,"bytesReceived":412000,"jitter":0.004,"jitterBufferDelay":17200,"jitterBufferEmittedCount":344000,"concealedSamples":101440,"silentConcealedSamples":90960,"concealmentEvents":6,"totalSamplesReceived":644000,"audioLevel":0.03,"totalAudioEnergy":1.06},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":4150,"bytesSent":329000},` +
			`{"id":"SA1","type":"media-source","kind":"audio","audioLevel":0.08,"totalAudioEnergy":0.65}` +
			`]}`,
		`{"pcId":"pc-1","ts":1794276906000,"stats":[` +
			`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.50},` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":5270,"packetsLost":40,"bytesReceived":421600,"jitter":0.045,"jitterBufferDelay":38800,"jitterBufferEmittedCount":488000,"concealedSamples":115840,"silentConcealedSamples":90960,"concealmentEvents":10,"totalSamplesReceived":788000,"audioLevel":0.02,"totalAudioEnergy":1.12},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":4300,"bytesSent":338000},` +
			`{"id":"SA1","type":"media-source","kind":"audio","audioLevel":0.05,"totalAudioEnergy":0.74}` +
			`]}`,
		`{"pcId":"pc-1","ts":1794276916000,"stats":[` +
			`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.04},` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":5770,"packetsLost":40,"bytesReceived":461600,"jitter":0.005,"jitterBufferDelay":62800,"jitterBufferEmittedCount":968000,"concealedSamples":115840,"silentConcealedSamples":90960,"concealmentEvents":10,"totalSamplesReceived":1268000,"audioLevel":0.04,"totalAudioEnergy":1.32},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":4800,"bytesSent":368000},` +
			`{"id":"SA1","type":"media-source","kind":"audio","audioLevel":0.06,"totalAudioEnergy":0.94}` +
			`]}`,
	}, "\n")

	res, err := NewPipeline().AnalyzeReader(context.Background(), strings.NewReader(input), "test.log", GroupByTopPCID)
	if err != nil {
		t.Fatalf("AnalyzeReader thất bại: %v", err)
	}
	if res.Summary.TotalSnapshots != 4 || res.Summary.TotalIntervals != 3 {
		t.Fatalf("kỳ vọng 4 snapshot và 3 nhịp, nhận snapshots=%d intervals=%d", res.Summary.TotalSnapshots, res.Summary.TotalIntervals)
	}

	// Nhịp 1 (3s): kiểm tra delta, bitrate, jitter buffer delay (7200/144000*1000 = 50ms)
	m0 := res.Timeline[0]
	if m0.DurationSec != 3.0 || m0.DeltaPacketsReceived != 150 || m0.DeltaPacketsSent != 150 {
		t.Fatalf("nhịp 0 không khớp: %+v", m0)
	}
	if math.Abs(m0.InboundBitrateKbps-32.0) > 1e-6 || math.Abs(m0.OutboundBitrateKbps-24.0) > 1e-6 {
		t.Fatalf("bitrate nhịp 0 sai: in=%.2f out=%.2f", m0.InboundBitrateKbps, m0.OutboundBitrateKbps)
	}
	if math.Abs(m0.JitterBufferDelayMs-50.0) > 1e-6 {
		t.Fatalf("kỳ vọng JitterBufferDelayMs=50.0, nhận %.2f", m0.JitterBufferDelayMs)
	}
	if m0.ActiveConcealedSamples != 480 || math.Abs(m0.InboundAvgAudioEnergy-0.02) > 1e-9 || math.Abs(m0.OutboundAvgAudioEnergy-0.05) > 1e-9 {
		t.Fatalf("chỉ số concealment/energy nhịp 0 sai: %+v", m0)
	}

	// Nhịp 2 (3s): giữ nguyên đỉnh giật lag (không bị làm phẳng theo phút)
	m1 := res.Timeline[1]
	if math.Abs(m1.PacketLossRatePct-20.0) > 1e-6 || math.Abs(m1.AudioRTTMs-500.0) > 1e-6 || math.Abs(m1.JitterMs-45.0) > 1e-6 {
		t.Fatalf("đỉnh giật lag nhịp 1 bị sai lệch: loss=%.2f rtt=%.2f jitter=%.2f", m1.PacketLossRatePct, m1.AudioRTTMs, m1.JitterMs)
	}
	if m1.ActiveConcealedSamples != 14400 || math.Abs(m1.ActiveConcealmentRatePct-10.0) > 1e-6 || m1.DeltaConcealmentEvents != 4 {
		t.Fatalf("chỉ số bù gói nhịp 1 sai: %+v", m1)
	}

	// Nhịp 3 (10s): kiểm tra tự động thích ứng chu kỳ 10s
	m2 := res.Timeline[2]
	if m2.DurationSec != 10.0 || math.Abs(m2.InboundPacketRate-50.0) > 1e-6 || math.Abs(m2.OutboundBitrateKbps-24.0) > 1e-6 {
		t.Fatalf("nhịp 2 (10s) tính sai: %+v", m2)
	}

	// Kiểm tra tổng hợp toàn phiên (chỉ cộng phần delta, không dính số nền ở snapshot 1)
	if res.Summary.TotalPacketsReceived != 770 || res.Summary.TotalPacketsLost != 30 || res.Summary.MaxRTTMs != 500.0 {
		t.Fatalf("summary không khớp: %+v", res.Summary)
	}
}

func TestMultiStreamSkipsSilentIdleStreams(t *testing.T) {
	// Giả lập log thực tế có 1 stream đang nói (IN_ACTIVE) và 1 stream im lặng ngừng gói (IN_IDLE) nhưng vẫn tự tăng silentConcealedSamples.
	input := strings.Join([]string{
		`{"pcId":"pc-main","ts":1794276900000,"stats":[` +
			`{"id":"IN_ACTIVE","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":100,"bytesReceived":4000,"jitter":0.004,"concealedSamples":0,"silentConcealedSamples":0,"totalSamplesReceived":48000,"audioLevel":0.05},` +
			`{"id":"IN_IDLE","type":"inbound-rtp","kind":"audio","ssrc":2,"packetsReceived":50,"bytesReceived":2000,"jitter":0.020,"concealedSamples":100000,"silentConcealedSamples":100000,"totalSamplesReceived":148000,"audioLevel":0}` +
			`]}`,
		`{"pcId":"pc-main","ts":1794276903000,"stats":[` +
			`{"id":"IN_ACTIVE","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":250,"bytesReceived":10000,"jitter":0.004,"concealedSamples":7200,"silentConcealedSamples":0,"totalSamplesReceived":192000,"audioLevel":0.06},` +
			`{"id":"IN_IDLE","type":"inbound-rtp","kind":"audio","ssrc":2,"packetsReceived":50,"bytesReceived":2000,"jitter":0.020,"concealedSamples":244000,"silentConcealedSamples":244000,"totalSamplesReceived":292000,"audioLevel":0}` +
			`]}`,
	}, "\n")

	metrics, err := NewStreamParser().ParseStream(context.Background(), strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseStream thất bại: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("kỳ vọng 1 nhịp, nhận %d", len(metrics))
	}

	m := metrics[0]
	// Stream IN_IDLE không nhận gói mới nên không được cộng vào DeltaTotalSamplesReceived hay pha loãng JitterMs.
	if m.DeltaTotalSamplesReceived != 144000 {
		t.Fatalf("kỳ vọng DeltaTotalSamplesReceived=144000 (bỏ qua stream idle), nhận %d", m.DeltaTotalSamplesReceived)
	}
	if math.Abs(m.ActiveConcealmentRatePct-5.0) > 1e-6 {
		t.Fatalf("kỳ vọng ActiveConcealmentRatePct=5.0%%, nhận %.2f%%", m.ActiveConcealmentRatePct)
	}
	if math.Abs(m.JitterMs-4.0) > 1e-6 {
		t.Fatalf("kỳ vọng JitterMs=4.0ms (không bị nhiễu bởi stream idle), nhận %.2fms", m.JitterMs)
	}
}

func TestParseMultilineMalformedAndGroupByPCID(t *testing.T) {
	input := strings.Join([]string{
		`{"systemInformation":{"browserName":"Chrome"}}`,
		`{"ts":"1794276899734", "type": "client-info","stats": [{"connection": {"network": ""}, "{"systemInformation":{"ram":16}}}}}]`,
		`{"pcId":"pc-idle","ts":1794276900000,"stats":[{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":2,"bytesReceived":100}]}`,
		`{"pcId":"pc-idle","ts":1794276903000,"stats":[{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":4,"bytesReceived":200}]}`,
		// Snapshot nhiều dòng cho pc-active (chiều gửi + remote-inbound fallback RTT)
		`{"pcId":"pc-active","ts":1794276900000,"stats":[`,
		`{"id":"RIA1","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"roundTripTime":0.065,"packetsLost":1,"jitter":0.01},`,
		`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":100,"bytesSent":8000}`,
		`]}`,
		`{"pcId":"pc-active","ts":1794276905000,"stats":[`,
		`{"id":"RIA1","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"roundTripTime":0.065,"packetsLost":4,"jitter":0.015},`,
		`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":350,"bytesSent":28000}`,
		`]}`,
	}, "\n")

	pipe := NewPipeline()
	res, err := pipe.AnalyzeReader(context.Background(), strings.NewReader(input), "sample.log", GroupByPCID)
	if err != nil {
		t.Fatalf("AnalyzeReader thất bại: %v", err)
	}
	if len(res.ByPCID) != 2 {
		t.Fatalf("kỳ vọng 2 PCID trong ByPCID, nhận %d", len(res.ByPCID))
	}
	if len(res.Timeline) != 1 || res.Timeline[0].PCID != "pc-active" {
		t.Fatalf("kỳ vọng pc-active làm PCID chính, nhận %+v", res.Timeline)
	}
	if res.Timeline[0].DurationSec != 5.0 || res.Timeline[0].AudioRTTMs != 65.0 || res.Timeline[0].DeltaRemotePacketsLost != 3 {
		t.Fatalf("chỉ số pc-active không khớp: %+v", res.Timeline[0])
	}

	// groupBy không hợp lệ phải trả lỗi
	if _, err := pipe.AnalyzeReader(context.Background(), strings.NewReader(input), "sample.log", "room"); err == nil {
		t.Fatalf("kỳ vọng lỗi với groupBy=room")
	}
}
