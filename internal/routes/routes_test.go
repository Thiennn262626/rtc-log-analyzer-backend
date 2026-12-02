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

	for _, path := range []string{"/", "/dashboard"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatalf("GET %s lỗi: %v", path, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s kỳ vọng 200, nhận %d", path, resp.StatusCode)
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), "WebRTC Audio Log Analyzer") {
			t.Fatalf("GET %s không trả về trang dashboard", path)
		}
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health thất bại: err=%v resp=%v", err, resp)
	}
}
