package entities

import "time"

// ProtocolType represents supported L4-L7 communication protocols
type ProtocolType string

const (
	ProtocolTCP   ProtocolType = "TCP"
	ProtocolUDP   ProtocolType = "UDP"
	ProtocolGTPU  ProtocolType = "GTP-U"
	ProtocolDNS   ProtocolType = "DNS"
	ProtocolTLS   ProtocolType = "TLS"
	ProtocolHTTP  ProtocolType = "HTTP"
	ProtocolSIP   ProtocolType = "SIP"
	ProtocolRTP   ProtocolType = "RTP"
)

// PacketMetadata represents normalized header metadata extracted without payload decryption
type PacketMetadata struct {
	PacketID      string       `json:"packet_id"`
	Timestamp     time.Time    `json:"timestamp"`
	Protocol      ProtocolType `json:"protocol"`
	SrcIP         string       `json:"src_ip"`
	SrcPort       int          `json:"src_port"`
	DstIP         string       `json:"dst_ip"`
	DstPort       int          `json:"dst_port"`
	Length        int          `json:"length"`
	TCPFlags      string       `json:"tcp_flags,omitempty"`
	SeqNum        uint32       `json:"seq_num,omitempty"`
	AckNum        uint32       `json:"ack_num,omitempty"`
	WindowSize    uint16       `json:"window_size,omitempty"`
	TEID          string       `json:"teid,omitempty"` // 3GPP GTP-U Tunnel Endpoint Identifier
	RTTMillis     float64      `json:"rtt_ms"`
	IsRetransmit  bool         `json:"is_retransmit"`
	IsDuplicateAck bool        `json:"is_duplicate_ack"`
}

// FlowSummary represents aggregated stream analytics
type FlowSummary struct {
	FlowID              string       `json:"flow_id"`
	Protocol            ProtocolType `json:"protocol"`
	TotalPackets        int64        `json:"total_packets"`
	TotalBytes          int64        `json:"total_bytes"`
	RetransmissionCount int64        `json:"retransmission_count"`
	RetransmissionRate  float64      `json:"retransmission_rate_pct"`
	AverageRTT          float64      `json:"avg_rtt_ms"`
	MaxRTT              float64      `json:"max_rtt_ms"`
	AnomalyDetected     bool         `json:"anomaly_detected"`
	Diagnosis           string       `json:"diagnosis"`
}
