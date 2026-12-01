package model

// media-source/inbound-rtp/outbound-rtp/candidate-pair/transport
const (
	TypeCandidatePair string = "candidate-pair"
	TypeInboundRtp    string = "inbound-rtp"  //chieu nhan ve
	TypeOutboundRtp   string = "outbound-rtp" //chieu gui di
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
