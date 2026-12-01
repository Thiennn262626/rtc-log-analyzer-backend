package model

type RawLineSnapshot struct {
	PCID  string
	TS    int64
	Stats []RawStats
}

type RawStats struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`      // media-source/inbound-rtp/outbound-rtp/candidate-pair/transport
	Kind      string  `json:"kind"`      // audio/video
	MediaType string  `json:"mediaType"` // la ten cu cua Kind, nen kiem tra ca 2
	Timestamp float64 `json:"timestamp"` // thoi diem tao stat
	SSRC      uint32  `json:"ssrc"`

	//
	Nominated bool   `json:"nominated"` // trong candidate-pair neu nominated == true thi moi lay RTT
	State     string `json:"state"`     // open/succeeded/in-progress

	// tinh delta
	PacketsSent      int64   `json:"packetsSent"`      // tong goi RTP da gui di 		| outbound-rtp
	PacketsReceived  int64   `json:"packetsReceived"`  // tong goi RTP da nhan duoc 	| inbound-rtp
	PacketsLost      int64   `json:"packetsLost"`      // tong goi RTP mat 				| inbound-rtp / remote-inbound-rtp
	PacketsDiscarded int64   `json:"packetsDiscarded"` // goi bi bo do den tre qua jitter buffer | inbound-rtp
	FractionLost     float64 `json:"fractionLost"`     // ti le mat goi (0.0 - 1.0) | remote-inbound-rtp

	// tong so byte RTP da gui/nhan -> phai tinh delta de tinh bitrate
	BytesSent     int64 `json:"bytesSent"`
	BytesReceived int64 `json:"bytesReceived"`

	//chong bien thien do tre
	Jitter                         float64 `json:"jitter"`                         // do bien thien khoan cach giua cac goi RTP (giay)
	JitterBufferDelay              float64 `json:"jitterBufferDelay"`              // tong thoi gian tich luy cua cac goi am thanh nam cho trong jitter buffer
	JitterBufferEmittedCount       int64   `json:"jitterBufferEmittedCount"`       // tong so mau am thanh
	InsertedSamplesForDeceleration int64   `json:"insertedSamplesForDeceleration"` // so mau chen them de lam cham audio | inbound-rtp
	RemovedSamplesForAcceleration  int64   `json:"removedSamplesForAcceleration"`  // so mau bi cat bo de tua nhanh audio | inbound-rtp

	// bu dap mat/tre goi
	ConcealedSamples       int64 `json:"concealedSamples"`       // tong so am tham duoc tao ra de bu | inbound-rtp
	SilentConcealedSamples int64 `json:"silentConcealedSamples"` // phan im lang duoc bu trong so cac concealedSamples
	ConcealmentEvents      int64 `json:"concealmentEvents"`      //so lan xay ra su kien bu goi

	//
	TotalSamplesReceived int64 `json:"totalSamplesReceived"` //ty le am thanh bu: (ConcealedSamples/TotalSamplesReceived)*100 nen tu 1-2%

	//tin hieu am thanh
	AudioLevel       float64 `json:"audioLevel"`       // 0.0-1.0 (media-source/inpound-rtp)
	TotalAudioEnergy float64 `json:"totalAudioEnergy"` //nang luong am thanh tich luy theo thoi gian (noi nhieu hay im lang) | "type": "media-source"

	//toc do di tu may gui den may chu va tro lai -> phan anh toc do mang
	RoundTripTime             float64 `json:"roundTripTime"`
	TotalRoundTripTime        float64 `json:"totalRoundTripTime"`
	RoundTripTimeMeasurements int64   `json:"roundTripTimeMeasurements"`
	CurrentRoundTripTime      float64 `json:"currentRoundTripTime"` // candidate-pair
}

//audio_rtt_ms: currentRoundTripTime * 1000
