package analyzer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"webrtc-log-analyzer/internal/core/model"
)

const maxPendingSnapshotBytes = 4 * 1024 * 1024

// StreamParser streams raw WebRTC log snapshots from an io.Reader and extracts audio metrics.
type StreamParser interface {
	ParseIntoAggregator(ctx context.Context, r io.Reader) (Aggregator, error)
	ParseStream(ctx context.Context, r io.Reader) ([]model.MinuteMetric, error)
}

type streamParser struct {
	newAggregator func() Aggregator
}

// NewStreamParser returns a StreamParser backed by the default MinuteAggregator.
func NewStreamParser() StreamParser {
	return NewStreamParserWithAggregator(NewMinuteAggregator)
}

// NewStreamParserWithAggregator returns a StreamParser using a custom Aggregator factory.
func NewStreamParserWithAggregator(factory func() Aggregator) StreamParser {
	if factory == nil {
		factory = NewMinuteAggregator
	}
	return &streamParser{newAggregator: factory}
}

func (p *streamParser) ParseIntoAggregator(ctx context.Context, r io.Reader) (Aggregator, error) {
	reader := bufio.NewReaderSize(r, 256*1024) // 256KB read buffer
	lineNum := 0

	agg := p.newAggregator()
	var pending bytes.Buffer
	pendingStartLine := 0

	processLine := func(raw model.RawLineSnapshot) {
		if len(raw.Stats) == 0 || raw.PCID == "" {
			return
		}
		report := p.extractAudioReport(raw)
		agg.AddReport(report)
	}

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			lineNum++
			line = bytes.TrimSpace(line)
			if len(line) > 0 {
				p.handleStreamLine(line, lineNum, &pending, &pendingStartLine, processLine)
			}
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	if pending.Len() > 0 {
		var raw model.RawLineSnapshot
		if jsonErr := json.Unmarshal(pending.Bytes(), &raw); jsonErr != nil {
			log.Printf("[StreamParser] Warning: Skipping incomplete multiline snapshot at line %d: %v\n", pendingStartLine, jsonErr)
		} else {
			processLine(raw)
		}
	}

	return agg, nil
}

func (p *streamParser) ParseStream(ctx context.Context, r io.Reader) ([]model.MinuteMetric, error) {
	agg, err := p.ParseIntoAggregator(ctx, r)
	if err != nil {
		return nil, err
	}
	return agg.BuildMinuteMetrics(), nil
}

func (p *streamParser) handleStreamLine(
	line []byte,
	lineNum int,
	pending *bytes.Buffer,
	pendingStartLine *int,
	onParsed func(model.RawLineSnapshot),
) {
	if pending.Len() > 0 {
		if isTopLevelRecordStart(line) {
			log.Printf("[StreamParser] Warning: Discarding incomplete snapshot starting at line %d before line %d\n", *pendingStartLine, lineNum)
			pending.Reset()
		} else {
			if pending.Len()+len(line)+1 > maxPendingSnapshotBytes {
				log.Printf("[StreamParser] Warning: Snapshot starting at line %d exceeded %d bytes; discarding\n", *pendingStartLine, maxPendingSnapshotBytes)
				pending.Reset()
				return
			}
			pending.WriteByte(' ')
			pending.Write(line)
			if bytes.HasSuffix(line, []byte("}")) {
				var raw model.RawLineSnapshot
				if jsonErr := json.Unmarshal(pending.Bytes(), &raw); jsonErr == nil {
					pending.Reset()
					onParsed(raw)
				}
			}
			return
		}
	}

	if !bytes.HasPrefix(line, []byte("{")) {
		return
	}

	if bytes.HasSuffix(line, []byte("}")) || bytes.HasSuffix(line, []byte("}]")) {
		var raw model.RawLineSnapshot
		if jsonErr := json.Unmarshal(line, &raw); jsonErr == nil {
			onParsed(raw)
			return
		} else if !bytes.Contains(line, []byte(`"pcId"`)) {
			log.Printf("[StreamParser] Warning: Skipping malformed line %d: %v\n", lineNum, jsonErr)
			return
		}
	}

	// Start buffering a multi-line JSON snapshot (must begin with a JSON object).
	*pendingStartLine = lineNum
	pending.Write(line)
}

func isTopLevelRecordStart(line []byte) bool {
	return bytes.HasPrefix(line, []byte(`{"pcId"`)) ||
		bytes.HasPrefix(line, []byte(`{"systemInformation"`)) ||
		bytes.HasPrefix(line, []byte(`{"ts"`))
}

func (p *streamParser) extractAudioReport(raw model.RawLineSnapshot) model.SnapshotReport {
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

	var totalRemoteJitter, totalRemoteFractionLost float64
	var remoteInboundCount int

	for _, entry := range raw.Stats {
		if entry.Type != model.TypeInboundRtp &&
			entry.Type != model.TypeOutboundRtp &&
			entry.Type != model.TypeRemoteInbound &&
			entry.Type != model.TypeMediaSource {
			continue
		}
		if entry.Kind != model.KindAudio && entry.MediaType != model.KindAudio {
			continue
		}

		kind := entry.Kind
		if kind == "" {
			kind = entry.MediaType
		}

		stream := toAudioStreamStats(entry, kind, rttms)

		switch entry.Type {
		case model.TypeInboundRtp:
			report.InboundStreams = append(report.InboundStreams, stream)
			report.TotalPacketsReceived += entry.PacketsReceived
			report.TotalPacketsLost += entry.PacketsLost
			report.TotalPacketsDiscarded += entry.PacketsDiscarded
			report.TotalBytesReceived += entry.BytesReceived
			report.TotalConcealedSamples += entry.ConcealedSamples
			report.TotalInsertedSamplesForDeceleration += entry.InsertedSamplesForDeceleration
			report.TotalRemovedSamplesForAcceleration += entry.RemovedSamplesForAcceleration
			totalJitter += entry.Jitter
			totalJitterBufferDelay += entry.JitterBufferDelay
			totalJitterBufferEmittedCount += entry.JitterBufferEmittedCount
			totalAudioLevel += entry.AudioLevel
			inboundCount++
		case model.TypeOutboundRtp:
			report.OutboundStreams = append(report.OutboundStreams, stream)
			report.TotalPacketsSent += entry.PacketsSent
			report.TotalBytesSent += entry.BytesSent
		case model.TypeRemoteInbound:
			report.RemoteInboundStreams = append(report.RemoteInboundStreams, stream)
			report.TotalRemotePacketsLost += entry.PacketsLost
			totalRemoteJitter += entry.Jitter
			totalRemoteFractionLost += entry.FractionLost
			remoteInboundCount++
		case model.TypeMediaSource:
			report.MediaSources = append(report.MediaSources, stream)
		}
	}

	if inboundCount > 0 {
		report.AvgJitter = (1000 * totalJitter) / float64(inboundCount)
		report.AvgJitterBufferDelay = totalJitterBufferDelay / float64(inboundCount)
		report.AvgJitterEmittedCount = float64(totalJitterBufferEmittedCount) / float64(inboundCount)
		report.AvgAudioLevel = totalAudioLevel / float64(inboundCount)
	}
	if remoteInboundCount > 0 {
		report.AvgRemoteJitter = (1000 * totalRemoteJitter) / float64(remoteInboundCount)
		report.AvgRemoteFractionLostPct = (totalRemoteFractionLost / float64(remoteInboundCount)) * 100.0
	}

	return report
}

func toAudioStreamStats(entry model.RawStats, kind string, rttms float64) model.AudioStreamStats {
	return model.AudioStreamStats{
		ID:                             entry.ID,
		Type:                           entry.Type,
		Kind:                           kind,
		SSRC:                           entry.SSRC,
		Timestamp:                      entry.Timestamp,
		PacketsSent:                    entry.PacketsSent,
		PacketsReceived:                entry.PacketsReceived,
		PacketsLost:                    entry.PacketsLost,
		PacketsDiscarded:               entry.PacketsDiscarded,
		FractionLost:                   entry.FractionLost,
		BytesSent:                      entry.BytesSent,
		BytesReceived:                  entry.BytesReceived,
		Jitter:                         entry.Jitter,
		JitterBufferDelay:              entry.JitterBufferDelay,
		JitterBufferEmittedCount:       entry.JitterBufferEmittedCount,
		InsertedSamplesForDeceleration: entry.InsertedSamplesForDeceleration,
		RemovedSamplesForAcceleration:  entry.RemovedSamplesForAcceleration,
		ConcealedSamples:               entry.ConcealedSamples,
		SilentConcealedSamples:         entry.SilentConcealedSamples,
		ConcealmentEvents:              entry.ConcealmentEvents,
		AudioLevel:                     entry.AudioLevel,
		TotalSamplesReceived:           entry.TotalSamplesReceived,
		TotalAudioEnergy:               entry.TotalAudioEnergy,
		AudioRTTMs:                     rttms,
	}
}

func extractRTT(stats []model.RawStats) float64 {
	var nominatedRTT float64
	var fallbackRTT float64
	var remoteInboundRTT float64

	for _, entry := range stats {
		if entry.Type == model.TypeCandidatePair && entry.CurrentRoundTripTime > 0 {
			rttMs := entry.CurrentRoundTripTime * 1000
			isSucceeded := entry.State == model.StateSucceeded

			if entry.Nominated && isSucceeded {
				if nominatedRTT == 0 || rttMs < nominatedRTT {
					nominatedRTT = rttMs
				}
				continue
			}

			if isSucceeded && (fallbackRTT == 0 || rttMs < fallbackRTT) {
				fallbackRTT = rttMs
			}
			continue
		}

		if entry.Type == model.TypeRemoteInbound && (entry.Kind == model.KindAudio || entry.MediaType == model.KindAudio) {
			var rttMs float64
			if entry.RoundTripTime > 0 {
				rttMs = entry.RoundTripTime * 1000
			} else if entry.TotalRoundTripTime > 0 && entry.RoundTripTimeMeasurements > 0 {
				rttMs = (entry.TotalRoundTripTime / float64(entry.RoundTripTimeMeasurements)) * 1000
			}
			if rttMs > 0 && (remoteInboundRTT == 0 || rttMs < remoteInboundRTT) {
				remoteInboundRTT = rttMs
			}
		}
	}

	if nominatedRTT > 0 {
		return nominatedRTT
	}
	if fallbackRTT > 0 {
		return fallbackRTT
	}
	return remoteInboundRTT
}
