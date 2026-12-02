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

// SnapshotScanner đọc tuần tự từng SnapshotReport hợp lệ từ io.Reader theo luồng thẳng.
type SnapshotScanner interface {
	Scan(ctx context.Context) bool
	Report() model.SnapshotReport
	Err() error
}

// StreamParser đọc tuần tự log WebRTC từ io.Reader và trích xuất chỉ số audio.
type StreamParser interface {
	ParseIntoAnalyzer(ctx context.Context, r io.Reader, analyzer IntervalAnalyzer) error
	ParseStream(ctx context.Context, r io.Reader) ([]model.IntervalMetric, error)
}

type snapshotScanner struct {
	reader           *bufio.Reader
	lineNum          int
	pending          bytes.Buffer
	pendingStartLine int
	done             bool
	curr             model.SnapshotReport
	err              error
}

// NewSnapshotScanner khởi tạo scanner với bộ đệm đọc 256KB.
func NewSnapshotScanner(r io.Reader) SnapshotScanner {
	return &snapshotScanner{
		reader: bufio.NewReaderSize(r, 256*1024),
	}
}

// Scan đọc đến snapshot audio hợp lệ tiếp theo; trả false khi hết dữ liệu hoặc gặp lỗi.
func (s *snapshotScanner) Scan(ctx context.Context) bool {
	if s.done || s.err != nil {
		return false
	}

	for {
		select {
		case <-ctx.Done():
			s.err = ctx.Err()
			return false
		default:
		}

		line, err := s.reader.ReadBytes('\n')
		if len(line) > 0 {
			s.lineNum++
			line = bytes.TrimSpace(line)
			if len(line) > 0 {
				raw, ok := parseStreamLine(line, s.lineNum, &s.pending, &s.pendingStartLine)
				if ok && len(raw.Stats) > 0 && raw.PCID != "" {
					s.curr = extractAudioReport(raw)
					return true
				}
			}
		}

		if err != nil {
			if err != io.EOF {
				s.err = err
				return false
			}
			s.done = true
			if s.pending.Len() > 0 {
				var raw model.RawLineSnapshot
				if jsonErr := json.Unmarshal(s.pending.Bytes(), &raw); jsonErr != nil {
					log.Printf("[StreamParser] Bỏ qua snapshot nhiều dòng chưa hoàn chỉnh ở dòng %d: %v\n", s.pendingStartLine, jsonErr)
				} else if len(raw.Stats) > 0 && raw.PCID != "" {
					s.pending.Reset()
					s.curr = extractAudioReport(raw)
					return true
				}
				s.pending.Reset()
			}
			return false
		}
	}
}

// Report trả về snapshot vừa đọc được ở lần gọi Scan gần nhất.
func (s *snapshotScanner) Report() model.SnapshotReport {
	return s.curr
}

// Err trả về lỗi đọc stream (nếu có) sau khi Scan dừng.
func (s *snapshotScanner) Err() error {
	return s.err
}

type streamParser struct{}

// NewStreamParser khởi tạo StreamParser mặc định.
func NewStreamParser() StreamParser {
	return &streamParser{}
}

// ParseIntoAnalyzer đọc từng dòng log từ r, trích xuất audio stats và đẩy thẳng vào analyzer.
func (p *streamParser) ParseIntoAnalyzer(ctx context.Context, r io.Reader, analyzer IntervalAnalyzer) error {
	scanner := NewSnapshotScanner(r)
	for scanner.Scan(ctx) {
		analyzer.AddReport(scanner.Report())
	}
	return scanner.Err()
}

// ParseStream đọc toàn bộ stream và trả về timeline của PCID chính theo độ phân giải gốc của log.
func (p *streamParser) ParseStream(ctx context.Context, r io.Reader) ([]model.IntervalMetric, error) {
	analyzer := NewIntervalAnalyzer()
	if err := p.ParseIntoAnalyzer(ctx, r, analyzer); err != nil {
		return nil, err
	}
	return analyzer.BuildPrimaryTimeline(), nil
}

func parseStreamLine(
	line []byte,
	lineNum int,
	pending *bytes.Buffer,
	pendingStartLine *int,
) (model.RawLineSnapshot, bool) {
	if pending.Len() > 0 {
		if isTopLevelRecordStart(line) {
			log.Printf("[StreamParser] Bỏ qua snapshot chưa hoàn chỉnh từ dòng %d trước dòng %d\n", *pendingStartLine, lineNum)
			pending.Reset()
		} else {
			if pending.Len()+len(line)+1 > maxPendingSnapshotBytes {
				log.Printf("[StreamParser] Snapshot từ dòng %d vượt quá %d bytes, đã bỏ qua\n", *pendingStartLine, maxPendingSnapshotBytes)
				pending.Reset()
				return model.RawLineSnapshot{}, false
			}
			pending.WriteByte(' ')
			pending.Write(line)
			if bytes.HasSuffix(line, []byte("}")) {
				var raw model.RawLineSnapshot
				if jsonErr := json.Unmarshal(pending.Bytes(), &raw); jsonErr == nil {
					pending.Reset()
					return raw, true
				}
			}
			return model.RawLineSnapshot{}, false
		}
	}

	if !bytes.HasPrefix(line, []byte("{")) {
		return model.RawLineSnapshot{}, false
	}

	if bytes.HasSuffix(line, []byte("}")) || bytes.HasSuffix(line, []byte("}]")) {
		var raw model.RawLineSnapshot
		if jsonErr := json.Unmarshal(line, &raw); jsonErr == nil {
			return raw, true
		} else if !bytes.Contains(line, []byte(`"pcId"`)) {
			log.Printf("[StreamParser] Bỏ qua dòng lỗi %d: %v\n", lineNum, jsonErr)
			return model.RawLineSnapshot{}, false
		}
	}

	// Bắt đầu gom snapshot JSON nhiều dòng (phải mở đầu bằng '{').
	*pendingStartLine = lineNum
	pending.Write(line)
	return model.RawLineSnapshot{}, false
}

func isTopLevelRecordStart(line []byte) bool {
	return bytes.HasPrefix(line, []byte(`{"pcId"`)) ||
		bytes.HasPrefix(line, []byte(`{"systemInformation"`)) ||
		bytes.HasPrefix(line, []byte(`{"ts"`))
}

func extractAudioReport(raw model.RawLineSnapshot) model.SnapshotReport {
	rttms := extractRTT(raw.Stats)
	report := model.SnapshotReport{
		PCID:       raw.PCID,
		Timestamp:  raw.TS,
		AudioRTTMs: rttms,
	}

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
		case model.TypeOutboundRtp:
			report.OutboundStreams = append(report.OutboundStreams, stream)
		case model.TypeRemoteInbound:
			report.RemoteInboundStreams = append(report.RemoteInboundStreams, stream)
		case model.TypeMediaSource:
			report.MediaSources = append(report.MediaSources, stream)
		}
	}

	return report
}

func toAudioStreamStats(entry model.RawStats, kind string, rttms float64) model.AudioStreamStats {
	streamRTT := rttms
	if entry.Type == model.TypeRemoteInbound {
		if entry.RoundTripTime > 0 {
			streamRTT = entry.RoundTripTime * 1000
		} else if entry.TotalRoundTripTime > 0 && entry.RoundTripTimeMeasurements > 0 {
			streamRTT = (entry.TotalRoundTripTime / float64(entry.RoundTripTimeMeasurements)) * 1000
		}
	}

	return model.AudioStreamStats{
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
		AudioRTTMs:               streamRTT,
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
