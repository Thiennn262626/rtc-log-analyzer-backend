package analyzer

import (
	"context"
	"math"
	"strings"
	"testing"
)

func TestSnapshotScannerMultilineAndMalformed(t *testing.T) {
	input := strings.Join([]string{
		`{"systemInformation":{"browserName":"Chrome"}}`,
		`{"ts":"1794276899734", "type": "client-info","stats": [{"connection": {"network": ""}, "{"systemInformation":{"ram":16}}}}}]`,
		`{"pcId":"pc-1","ts":1794276900000,"stats":[`,
		`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},`,
		`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":100,"bytesReceived":4000}`,
		`]}`,
		`{"pcId":"pc-1","ts":1794276903000,"stats":[`,
		`{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.04},`,
		`{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":250,"packetsLost":5,"bytesReceived":10000,"jitter":0.005}`,
		`]}`,
	}, "\n")

	scanner := NewSnapshotScanner(strings.NewReader(input))
	ia := NewIntervalAnalyzer()
	ctx := context.Background()

	for scanner.Scan(ctx) {
		ia.AddReport(scanner.Report())
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("Scan thất bại: %v", err)
	}

	timeline := ia.BuildPrimaryTimeline()
	if len(timeline) != 1 {
		t.Fatalf("kỳ vọng 1 nhịp (2 snapshot đa dòng), nhận %d", len(timeline))
	}
	m := timeline[0]
	if m.DurationSec != 3.0 || m.DeltaPacketsReceived != 150 || m.DeltaPacketsLost != 5 || m.AudioRTTMs != 40.0 {
		t.Fatalf("chỉ số không khớp: %+v", m)
	}
}

func TestIntervalAnalyzerSkipsSilentIdleStreams(t *testing.T) {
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

	scanner := NewSnapshotScanner(strings.NewReader(input))
	ia := NewIntervalAnalyzer()
	for scanner.Scan(context.Background()) {
		ia.AddReport(scanner.Report())
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("Scan thất bại: %v", err)
	}

	timeline := ia.BuildPrimaryTimeline()
	if len(timeline) != 1 {
		t.Fatalf("kỳ vọng 1 nhịp, nhận %d", len(timeline))
	}
	m := timeline[0]
	if m.DeltaTotalSamplesReceived != 144000 || math.Abs(m.ActiveConcealmentRatePct-5.0) > 1e-6 || math.Abs(m.JitterMs-4.0) > 1e-6 {
		t.Fatalf("bị nhiễu bởi stream idle: %+v", m)
	}
}
