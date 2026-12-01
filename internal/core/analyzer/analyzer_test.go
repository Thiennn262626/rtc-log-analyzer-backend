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
