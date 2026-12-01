package analyzer

import (
	"context"
	"math"
	"strings"
	"testing"
)

func TestDeltaHelpersZeroWhenUnchanged(t *testing.T) {
	if got := calcDeltaInt64(100, 100); got != 0 {
		t.Fatalf("expected 0 when int64 unchanged, got %d", got)
	}
	if got := calcDeltaInt64(150, 100); got != 50 {
		t.Fatalf("expected 50, got %d", got)
	}
	if got := calcDeltaInt64(20, 100); got != 20 {
		t.Fatalf("expected reset value 20, got %d", got)
	}

	if got := calcDeltaF64(1.25, 1.25); got != 0 {
		t.Fatalf("expected 0 when float64 unchanged, got %v", got)
	}
	if got := calcDeltaF64(2.5, 1.25); math.Abs(got-1.25) > 1e-9 {
		t.Fatalf("expected 1.25, got %v", got)
	}
}

func TestParseStreamMultilineMalformedAndIdleCounters(t *testing.T) {
	input := strings.Join([]string{
		`{"systemInformation":{"browserName":"Chrome"}}`,
		`{"ts":"1794276899734", "type": "client-info","stats": [{"connection": {"network": ""}, "{"systemInformation":{"ram":16}}}}}]`,
		`{"pcId":"pc-main","ts":1794276900000,"stats":[` +
			`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.04},` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":100,"packetsLost":2,"bytesReceived":8000,"jitter":0.005,"jitterBufferDelay":2.0,"jitterBufferEmittedCount":100,"concealedSamples":500,"silentConcealedSamples":450,"totalSamplesReceived":5000,"audioLevel":0.02,"totalAudioEnergy":0.05},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":100,"bytesSent":16000}` +
			`]}`,
		// Multiline snapshot for the same minute where inbound counters stay unchanged (idle), outbound keeps sending, and media-source has audioLevel.
		`{"pcId":"pc-main","ts":1794276910000,"stats":[`,
		`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.04}`,
		``,
		`,{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1001,"packetsReceived":100,"packetsLost":2,"bytesReceived":8000,"jitter":0.005,"jitterBufferDelay":2.0,"jitterBufferEmittedCount":100,"concealedSamples":500,"silentConcealedSamples":450,"totalSamplesReceived":5000,"audioLevel":0.02,"totalAudioEnergy":0.05},`,
		`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2001,"packetsSent":600,"bytesSent":56000},`,
		`{"id":"MS1","type":"media-source","kind":"audio","audioLevel":0.08,"totalAudioEnergy":0.25}`,
		`]}`,
	}, "\n")

	metrics, err := NewStreamParser().ParseStream(context.Background(), strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseStream failed: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 minute metric, got %d", len(metrics))
	}

	m := metrics[0]
	// Unchanged inbound counters on snapshot 2 must NOT double-count snapshot 1!
	if m.PacketsReceived != 100 || m.PacketsLost != 2 || m.BytesReceived != 8000 {
		t.Fatalf("unexpected inbound totals: pkts=%d lost=%d bytes=%d", m.PacketsReceived, m.PacketsLost, m.BytesReceived)
	}
	// Outbound bytes must come from BytesSent (56000), not PacketsSent (600).
	if m.PacketsSent != 600 || m.BytesSent != 56000 {
		t.Fatalf("unexpected outbound totals: pkts=%d bytes=%d", m.PacketsSent, m.BytesSent)
	}
	// PacketLossRate must be percentage: 2 / (100 + 2) * 100 ~= 1.96078%
	expectedLossPct := (2.0 / 102.0) * 100.0
	if math.Abs(m.PacketLossRate-expectedLossPct) > 1e-6 {
		t.Fatalf("expected PacketLossRate ~%.4f%%, got %.4f%%", expectedLossPct, m.PacketLossRate)
	}
	// Active concealment: (500 - 450) / 5000 * 100 = 1.0%
	if math.Abs(m.ActiveConcealmentRatePct-1.0) > 1e-6 {
		t.Fatalf("expected ActiveConcealmentRatePct 1.0%%, got %.4f%%", m.ActiveConcealmentRatePct)
	}
	// AudioLevel picks max(inbound=0.02, media-source=0.08) = 0.08
	if math.Abs(m.AudioLevel-0.08) > 1e-6 {
		t.Fatalf("expected AudioLevel 0.08, got %.6f", m.AudioLevel)
	}
	if m.PacketLossScore != 0 {
		t.Fatalf("expected PacketLossScore 0 for 1.96%% loss, got %.2f", m.PacketLossScore)
	}
	if m.ConcealmentScore != 100 {
		t.Fatalf("expected ConcealmentScore 100 for 1.0%% concealment, got %.2f", m.ConcealmentScore)
	}
	if m.AudioActivityScore != 100 || m.BitrateScore != 100 {
		t.Fatalf("expected AudioActivityScore=100 & BitrateScore=100, got activity=%.2f bitrate=%.2f", m.AudioActivityScore, m.BitrateScore)
	}
}

func TestPickTopPCIDAndRemoteInboundRTTFallback(t *testing.T) {
	input := strings.Join([]string{
		`{"pcId":"pc-idle","ts":1794276900000,"stats":[` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":2,"bytesReceived":100}` +
			`]}`,
		`{"pcId":"pc-active","ts":1794276900000,"stats":[` +
			`{"id":"RIA1","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"roundTripTime":0.065},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":500,"bytesSent":40000}` +
			`]}`,
	}, "\n")

	metrics, err := NewStreamParser().ParseStream(context.Background(), strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseStream failed: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 minute metric, got %d", len(metrics))
	}
	if metrics[0].PCID != "pc-active" {
		t.Fatalf("expected pc-active to win over pc-idle, got %s", metrics[0].PCID)
	}
	if metrics[0].RTTms < 64.9 || metrics[0].RTTms > 65.1 {
		t.Fatalf("expected RTT 65.0ms from remote-inbound-rtp fallback, got %.2fms", metrics[0].RTTms)
	}
}

func TestPipelineGroupByPCIDAndRoom(t *testing.T) {
	input := strings.Join([]string{
		`{"pcId":"pc-idle","ts":1794276900000,"stats":[` +
			`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":2,"bytesReceived":100}` +
			`]}`,
		`{"pcId":"pc-active","ts":1794276900000,"stats":[` +
			`{"id":"RIA1","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"roundTripTime":0.065},` +
			`{"id":"OUT1","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":500,"bytesSent":40000}` +
			`]}`,
	}, "\n")

	pipe := NewPipeline()

	pcidRes, err := pipe.AnalyzeReader(context.Background(), strings.NewReader(input), "sample.log", GroupByPCID)
	if err != nil {
		t.Fatalf("AnalyzeReader pcid failed: %v", err)
	}
	if len(pcidRes.ByPCID) != 2 {
		t.Fatalf("expected 2 PCIDs in ByPCID, got %d", len(pcidRes.ByPCID))
	}
	if len(pcidRes.Timeline) != 1 || pcidRes.Timeline[0].PCID != "pc-active" {
		t.Fatalf("expected pc-active on top timeline, got %+v", pcidRes.Timeline)
	}

	roomRes, err := pipe.AnalyzeReader(context.Background(), strings.NewReader(input), "sample.log", GroupByRoom)
	if err != nil {
		t.Fatalf("AnalyzeReader room failed: %v", err)
	}
	if len(roomRes.Timeline) != 1 || roomRes.Timeline[0].PCID != "room" {
		t.Fatalf("expected room PCID in room mode, got %+v", roomRes.Timeline)
	}
	if roomRes.Timeline[0].PacketsReceived != 2 || roomRes.Timeline[0].PacketsSent != 500 {
		t.Fatalf("expected merged room packets (2 recv, 500 sent), got %d recv, %d sent",
			roomRes.Timeline[0].PacketsReceived, roomRes.Timeline[0].PacketsSent)
	}
}

func TestSnapshotTailMetricsAndDegradedSeconds(t *testing.T) {
	// 4 snapshots in the same minute (every 10s): 3 healthy, 1 severe spike (RTT 600ms, Jitter 40ms, 20% burst loss).
	input := strings.Join([]string{
		`{"pcId":"pc-spike","ts":1794276900000,"stats":[` +
			`{"id":"CP","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":500,"packetsLost":0,"bytesReceived":20000,"jitter":0.002}` +
			`]}`,
		`{"pcId":"pc-spike","ts":1794276910000,"stats":[` +
			`{"id":"CP","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":1000,"packetsLost":0,"bytesReceived":40000,"jitter":0.002}` +
			`]}`,
		`{"pcId":"pc-spike","ts":1794276920000,"stats":[` +
			`{"id":"CP","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.60},` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":1400,"packetsLost":100,"bytesReceived":56000,"jitter":0.040}` +
			`]}`,
		`{"pcId":"pc-spike","ts":1794276930000,"stats":[` +
			`{"id":"CP","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":1900,"packetsLost":100,"bytesReceived":76000,"jitter":0.002}` +
			`]}`,
	}, "\n")

	metrics, err := NewStreamParser().ParseStream(context.Background(), strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseStream failed: %v", err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 minute, got %d", len(metrics))
	}

	m := metrics[0]
	if math.Abs(m.MaxRTTMs-600.0) > 1e-6 {
		t.Fatalf("expected MaxRTTMs 600.0, got %.2f", m.MaxRTTMs)
	}
	if m.P95RTTMs <= m.RTTms {
		t.Fatalf("expected P95RTTMs (%.2f) > average RTTms (%.2f)", m.P95RTTMs, m.RTTms)
	}
	if m.RTTStdDevMs <= 0 || m.JitterStdDevMs <= 0 || m.PacketLossStdDev <= 0 {
		t.Fatalf("expected positive StdDevs, got rtt=%.2f jitter=%.2f loss=%.2f", m.RTTStdDevMs, m.JitterStdDevMs, m.PacketLossStdDev)
	}
	if math.Abs(m.MaxJitterMs-40.0) > 1e-6 {
		t.Fatalf("expected MaxJitterMs 40.0, got %.2f", m.MaxJitterMs)
	}
	if math.Abs(m.MaxPacketLossRate-20.0) > 1e-6 {
		t.Fatalf("expected MaxPacketLossRate 20.0%%, got %.2f%%", m.MaxPacketLossRate)
	}
	if m.MinMOS >= m.MOS {
		t.Fatalf("expected MinMOS (%.2f) < minute MOS (%.2f)", m.MinMOS, m.MOS)
	}
	if math.Abs(m.DegradedSeconds-10.0) > 1e-6 {
		t.Fatalf("expected DegradedSeconds 10.0s, got %.2f", m.DegradedSeconds)
	}
}

func TestRemoteInboundAndBufferSampleFields(t *testing.T) {
	input := strings.Join([]string{
		`{"pcId":"pc-1","ts":1794276900000,"stats":[` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":100,"packetsLost":0,"packetsDiscarded":2,"insertedSamplesForDeceleration":120,"removedSamplesForAcceleration":60,"bytesReceived":4000,"jitter":0.002},` +
			`{"id":"OUT","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":100,"bytesSent":4000},` +
			`{"id":"RI","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"jitter":0.015,"fractionLost":0.05,"packetsLost":5,"roundTripTime":0.04}` +
			`]}`,
		`{"pcId":"pc-1","ts":1794276910000,"stats":[` +
			`{"id":"IN","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":200,"packetsLost":0,"packetsDiscarded":5,"insertedSamplesForDeceleration":300,"removedSamplesForAcceleration":110,"bytesReceived":8000,"jitter":0.002},` +
			`{"id":"OUT","type":"outbound-rtp","kind":"audio","ssrc":2,"packetsSent":200,"bytesSent":8000},` +
			`{"id":"RI","type":"remote-inbound-rtp","kind":"audio","ssrc":2,"jitter":0.025,"fractionLost":0.15,"packetsLost":12,"roundTripTime":0.04}` +
			`]}`,
	}, "\n")

	res, err := NewPipeline().AnalyzeReader(context.Background(), strings.NewReader(input), "test.log", GroupByTopPCID)
	if err != nil {
		t.Fatalf("AnalyzeReader failed: %v", err)
	}
	m := res.Timeline[0]
	if m.PacketsDiscarded != 5 {
		t.Fatalf("expected PacketsDiscarded 5, got %d", m.PacketsDiscarded)
	}
	if m.InsertedSamplesForDeceleration != 300 || m.RemovedSamplesForAcceleration != 110 {
		t.Fatalf("unexpected buffer stretch samples: decel=%d accel=%d", m.InsertedSamplesForDeceleration, m.RemovedSamplesForAcceleration)
	}
	if m.RemotePacketsLost != 12 {
		t.Fatalf("expected RemotePacketsLost 12, got %d", m.RemotePacketsLost)
	}
	if math.Abs(m.RemoteJitterMs-20.0) > 1e-6 {
		t.Fatalf("expected RemoteJitterMs 20.0ms, got %.2f", m.RemoteJitterMs)
	}
	if math.Abs(m.RemoteFractionLostPct-10.0) > 1e-6 {
		t.Fatalf("expected RemoteFractionLostPct 10.0%%, got %.2f", m.RemoteFractionLostPct)
	}
	if res.Summary.TotalPacketsDiscarded != 5 || res.Summary.TotalRemotePacketsLost != 12 {
		t.Fatalf("unexpected summary totals: %+v", res.Summary)
	}
}
