package model

type RawLineSnapshot struct {
	PCID  string
	TS    int64
	Stats []RawStats
}

type RawStats struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`      // media-source / inbound-rtp / outbound-rtp / candidate-pair / transport
	Kind      string  `json:"kind"`      // audio / video
	MediaType string  `json:"mediaType"` // Tên cũ của Kind, cần kiểm tra cả hai
	Timestamp float64 `json:"timestamp"` // Thời điểm tạo stat
	SSRC      uint32  `json:"ssrc"`

	// Trạng thái candidate-pair để chọn luồng tính RTT
	Nominated bool   `json:"nominated"` // Chỉ lấy RTT khi candidate-pair có nominated == true
	State     string `json:"state"`     // open / succeeded / in-progress

	// Bộ đếm gói tin (tính delta giữa các snapshot)
	PacketsSent      int64   `json:"packetsSent"`      // Tổng gói RTP đã gửi (outbound-rtp)
	PacketsReceived  int64   `json:"packetsReceived"`  // Tổng gói RTP đã nhận (inbound-rtp)
	PacketsLost      int64   `json:"packetsLost"`      // Tổng gói RTP bị mất (inbound-rtp / remote-inbound-rtp)
	PacketsDiscarded int64   `json:"packetsDiscarded"` // Gói bị bỏ do đến trễ quá jitter buffer (inbound-rtp)
	FractionLost     float64 `json:"fractionLost"`     // Tỷ lệ mất gói 0.0 - 1.0 (remote-inbound-rtp)

	// Tổng byte RTP gửi/nhận (cần tính delta để suy ra bitrate)
	BytesSent     int64 `json:"bytesSent"`
	BytesReceived int64 `json:"bytesReceived"`

	// Jitter và bộ đệm chống biến thiên độ trễ
	Jitter                         float64 `json:"jitter"`                         // Độ biến thiên trễ giữa các gói RTP (giây)
	JitterBufferDelay              float64 `json:"jitterBufferDelay"`              // Tổng thời gian tích lũy chờ trong jitter buffer
	JitterBufferEmittedCount       int64   `json:"jitterBufferEmittedCount"`       // Tổng số mẫu âm thanh đã phát ra từ buffer
	InsertedSamplesForDeceleration int64   `json:"insertedSamplesForDeceleration"` // Số mẫu chèn thêm để làm chậm audio (inbound-rtp)
	RemovedSamplesForAcceleration  int64   `json:"removedSamplesForAcceleration"`  // Số mẫu cắt bớt để tăng tốc audio (inbound-rtp)

	// Bù đắp mất/trễ gói
	ConcealedSamples       int64 `json:"concealedSamples"`       // Tổng số mẫu âm thanh tạo bù (inbound-rtp)
	SilentConcealedSamples int64 `json:"silentConcealedSamples"` // Số mẫu im lặng trong tổng số concealedSamples
	ConcealmentEvents      int64 `json:"concealmentEvents"`      // Số lần xảy ra sự kiện bù gói

	// Tổng mẫu âm thanh đã nhận (tỷ lệ bù: (ConcealedSamples/TotalSamplesReceived)*100, nên dưới 1-2%)
	TotalSamplesReceived int64 `json:"totalSamplesReceived"`

	// Tín hiệu âm thanh
	AudioLevel       float64 `json:"audioLevel"`       // Mức âm lượng 0.0 - 1.0 (media-source / inbound-rtp)
	TotalAudioEnergy float64 `json:"totalAudioEnergy"` // Năng lượng âm thanh tích lũy theo thời gian (media-source)

	// Độ trễ khứ hồi mạng (RTT)
	RoundTripTime             float64 `json:"roundTripTime"`
	TotalRoundTripTime        float64 `json:"totalRoundTripTime"`
	RoundTripTimeMeasurements int64   `json:"roundTripTimeMeasurements"`
	CurrentRoundTripTime      float64 `json:"currentRoundTripTime"` // candidate-pair
}

// audio_rtt_ms = currentRoundTripTime * 1000
