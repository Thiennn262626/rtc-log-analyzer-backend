package model

// Các loại bản ghi WebRTC stats.
const (
	TypeCandidatePair string = "candidate-pair"
	TypeInboundRtp    string = "inbound-rtp"  // Chiều nhận về
	TypeOutboundRtp   string = "outbound-rtp" // Chiều gửi đi
	TypeRemoteInbound string = "remote-inbound-rtp"
	TypeMediaSource   string = "media-source"
	TypeTransport     string = "transport"
)

const (
	KindMedia string = "media"
	KindAudio string = "audio"
)

const (
	StateOpen       string = "open"
	StateSucceeded  string = "succeeded"
	StateInProgress string = "in-progress"
)
