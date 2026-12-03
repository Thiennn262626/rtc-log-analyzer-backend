package routes_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"webrtc-log-analyzer/internal/routes"
)

func TestDashboardAndHealthRoutes(t *testing.T) {
	app := routes.NewFiberApp()
	routes.RegisterRoutes(app)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if err != nil {
		t.Fatalf("GET /dashboard lỗi: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /dashboard kỳ vọng 200, nhận %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "WebRTC Audio Log Analyzer") {
		t.Fatalf("GET /dashboard không trả về trang dashboard")
	}

	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health thất bại: err=%v resp=%v", err, resp)
	}
}
