package web

import _ "embed"

// DashboardHTML chứa mã HTML của trang dashboard trực quan hóa kết quả phân tích WebRTC.
//
//go:embed dashboard.html
var DashboardHTML []byte
