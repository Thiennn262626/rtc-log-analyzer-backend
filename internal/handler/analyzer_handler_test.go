package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"webrtc-log-analyzer/internal/core/model"
	"webrtc-log-analyzer/internal/handler"
	"webrtc-log-analyzer/internal/routes"
	routes_v1 "webrtc-log-analyzer/internal/routes/v1"
	"webrtc-log-analyzer/internal/service"
	"webrtc-log-analyzer/pkg/s3"

	"github.com/gofiber/fiber/v3"
)

type stubS3 struct {
	buckets map[string]bool
	objects map[string]string
}

func (s *stubS3) GetObjectStream(_ context.Context, bucket, objectName string) (io.ReadCloser, error) {
	body, ok := s.objects[bucket+"/"+objectName]
	if !ok {
		return nil, io.EOF
	}
	return io.NopCloser(strings.NewReader(body)), nil
}

func (s *stubS3) ListObjects(_ context.Context, bucket, prefix string) ([]s3.ObjectInfo, error) {
	var out []s3.ObjectInfo
	for fullKey, val := range s.objects {
		b, key, _ := strings.Cut(fullKey, "/")
		if b == bucket && strings.HasPrefix(key, prefix) {
			out = append(out, s3.ObjectInfo{Key: key, Size: int64(len(val)), LastModified: time.Unix(1700000000, 0).UTC()})
		}
	}
	return out, nil
}

func (s *stubS3) CheckBucketExists(_ context.Context, bucket string) (bool, error) {
	return s.buckets[bucket], nil
}

func (s *stubS3) MakeBucket(_ context.Context, bucket string) error {
	s.buckets[bucket] = true
	return nil
}

func TestAnalyzerRoutes(t *testing.T) {
	sample := `{"pcId":"pc-1","ts":1794276900000,"stats":[{"id":"CP1","type":"candidate-pair","state":"succeeded","nominated":true,"currentRoundTripTime":0.03},{"id":"IN1","type":"inbound-rtp","kind":"audio","ssrc":1,"packetsReceived":100,"packetsLost":0,"bytesReceived":12000,"jitter":0.002,"jitterBufferDelay":1.5,"jitterBufferEmittedCount":100,"totalSamplesReceived":4800,"audioLevel":0.05}]}`
	s3Mock := &stubS3{
		buckets: map[string]bool{"rtc-log": true},
		objects: map[string]string{"rtc-log/log-test/sample.log": sample},
	}

	svc := service.NewAnalyzerService(s3Mock, "rtc-log")
	h := handler.NewAnalyzerHandler(svc)
	r := routes_v1.NewAnalyzerRoutes(h)

	app := fiber.New()
	routes.RegisterRoutes(app, r)

	// 1. GET /api/v1/analyzer/logs
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/analyzer/logs?prefix=log-test/", nil))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/analyzer/logs failed: err=%v resp=%v", err, resp)
	}

	// 2. POST /api/v1/analyzer/s3
	req := httptest.NewRequest(http.MethodPost, "/api/v1/analyzer/s3", strings.NewReader(`{"objectKey":"log-test/sample.log"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/v1/analyzer/s3 failed: err=%v resp=%v", err, resp)
	}
	var out model.AnalyzeResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode AnalyzeResult: %v", err)
	}
	if len(out.Timeline) != 1 || out.Summary.DurationMinutes != 1 {
		t.Fatalf("unexpected AnalyzeResult: %+v", out)
	}

	// 3. POST /api/v1/analyzer/upload
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "local.log")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(sample))
	_ = mw.Close()

	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/analyzer/upload?groupBy=room", &buf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err = app.Test(upReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/v1/analyzer/upload failed: err=%v resp=%v", err, resp)
	}

	// 4. Validation error -> 400
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/analyzer/s3", strings.NewReader(`{"objectKey":""}`))
	badReq.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(badReq)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty objectKey, got err=%v resp=%v", err, resp)
	}
}
