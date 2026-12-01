package analyzer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"webrtc-log-analyzer/internal/core/model"
)

type StreamParser struct{}

func NewStreamParser() *StreamParser {
	return &StreamParser{}
}

func (p *StreamParser) ParseStream(ctx context.Context, r io.Reader) error {
	reader := bufio.NewReaderSize(r, 256*1024) // 256KB read buffer
	lineNum := 0

	agg := NewMinuteAggregator()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			lineNum++
			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}

			// Quick filter: check if line contains "stats"
			if !bytes.Contains(line, []byte(`"stats"`)) {
				continue
			}

			var raw model.RawLineSnapshot
			if jsonErr := json.Unmarshal(line, &raw); jsonErr != nil {
				// Some client log lines might be malformed or non-standard, log warning and continue streaming
				log.Printf("[StreamParser] Warning: Skipping malformed line %d: %v\n", lineNum, jsonErr)
				continue
			}

			if len(raw.Stats) == 0 {
				continue
			}

			if raw.PCID == "" {
				continue
			}

			report := p.extractAudioReport(raw)

			agg.AddSReport(report)

		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
	}
	result := agg.BuildMinuteMetrics()
	fmt.Println("\n--- Timeline theo phút ---")
	for _, m := range result {
		fmt.Printf("  Phút %2d | Pkts(R:%5d S:%5d L:%3d) | Loss:%5.2f%% | RTT:%6.1fms | Jitter:%5.2fms | JitterBufferDelay:%5.2fms | AudioLevel:%.2f | MOS:%.2f | Score:%5.1f\n",
			m.MinuteTime.Minute(), m.PacketsReceived, m.PacketsSent, m.PacketsLost,
			m.PacketLossRate, m.RTTms, m.JitterMs, m.JitterBufferDelayMs,
			m.AudioLevel, m.MOS, m.AverageScore)
	}

	return nil
}

func (p *StreamParser) extractAudioReport(raw model.RawLineSnapshot) model.SnapshotReport {
	report := model.SnapshotReport{
		PCID:      raw.PCID,
		Timestamp: raw.TS,
	}

	rttms := extractRTT(raw.Stats)
	report.AudioRTTMs = rttms

	var totalJitter, totalJitterBufferDelay float64
	var totalJitterBufferEmittedCount int64
	var totalAudioLevel float64
	var inboundCount int

	// extract gia tri audio gui nhan
	for _, entry := range raw.Stats {
		//skip neu khong phai la goi gui/nhan
		if entry.Type != model.TypeInboundRtp && entry.Type != model.TypeOutboundRtp {
			continue
		}

		//skip neu khong phai chi so audio
		if entry.Kind != model.KindAudio && entry.MediaType != model.KindAudio {
			continue
		}

		kind := entry.Kind
		if kind == "" {
			kind = entry.MediaType
		}

		stream := model.AudioStreamStats{
			ID:                       entry.ID,
			Type:                     entry.Type,
			Kind:                     kind,
			SSRC:                     entry.SSRC,
			Timestamp:                entry.Timestamp,
			PacketsSent:              entry.PacketsSent,
			PacketsReceived:          entry.PacketsReceived,
			PacketsLost:              entry.PacketsLost,
			BytesSent:                entry.BytesSent,
			BytesReceived:            entry.BytesReceived,
			Jitter:                   entry.Jitter,
			JitterBufferDelay:        entry.JitterBufferDelay,
			JitterBufferEmittedCount: entry.JitterBufferEmittedCount,
			ConcealedSamples:         entry.ConcealedSamples,
			SilentConcealedSamples:   entry.SilentConcealedSamples,
			ConcealmentEvents:        entry.ConcealmentEvents,
			AudioLevel:               entry.AudioLevel,
			TotalSamplesReceived:     entry.TotalSamplesReceived,
			TotalAudioEnergy:         entry.TotalAudioEnergy,
			AudioRTTMs:               rttms,
		}

		switch entry.Type {
		case model.TypeInboundRtp:
			report.InboundStreams = append(report.InboundStreams, stream)

			//tong cac gia tri tich luy
			report.TotalPacketsReceived += entry.PacketsReceived
			report.TotalPacketsLost += entry.PacketsLost
			report.TotalBytesReceived += entry.BytesReceived
			report.TotalConcealedSamples += entry.ConcealedSamples
			totalJitter += entry.Jitter
			totalJitterBufferDelay += entry.JitterBufferDelay
			totalJitterBufferEmittedCount += entry.JitterBufferEmittedCount

			totalAudioLevel += entry.AudioLevel

			inboundCount++
		case model.TypeOutboundRtp:
			report.OutboundStreams = append(report.OutboundStreams, stream)

			report.TotalPacketsSent += entry.PacketsSent
			report.TotalBytesSent += entry.BytesSent
		}

	}

	if inboundCount > 0 {
		report.AvgJitter = (1000 * totalJitter) / float64(inboundCount)
		report.AvgJitterBufferDelay = totalJitterBufferDelay / float64(inboundCount)
		report.AvgJitterEmittedCount = float64(totalJitterBufferEmittedCount) / float64(inboundCount)

		report.AvgAudioLevel = totalAudioLevel / float64(inboundCount)

		//log.Printf("[StreamParser] pcid: %s time: %s | Jitter: %fms   |Jitter buffer: %fms   | Packet loss: %d	| Packet Received: %d	| Audio level: %fdB 	| RTTms: %f ms \n",
		//	report.PCID, time.UnixMilli(report.Timestamp), report.AvgJitter, report.AvgJitterBufferDelay, report.TotalPacketsLost, report.TotalPacketsReceived, report.AvgAudioLevel, report.AudioRTTMs,
		//)
	}

	return report
}

func extractRTT(stats []model.RawStats) float64 {
	var nominatedRTT float64
	var fallbackRTT float64

	for _, entry := range stats {
		if entry.Type != "candidate-pair" || entry.CurrentRoundTripTime <= 0 {
			continue
		}

		rttMs := entry.CurrentRoundTripTime * 1000
		isSucceeded := entry.State == "succeeded"

		if entry.Nominated && isSucceeded {
			if nominatedRTT == 0 || rttMs < nominatedRTT {
				nominatedRTT = rttMs
			}
			continue
		}

		if isSucceeded && (fallbackRTT == 0 || rttMs < fallbackRTT) {
			fallbackRTT = rttMs
		}
	}

	if nominatedRTT > 0 {
		return nominatedRTT
	}
	return fallbackRTT
}

func onSnapshot(report model.SnapshotReport) error {
	return nil
}
