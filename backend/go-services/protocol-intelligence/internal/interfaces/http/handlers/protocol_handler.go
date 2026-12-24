package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nexus-net/protocol-intelligence/internal/domain/entities"
	"github.com/nexus-net/protocol-intelligence/internal/domain/services"
)

type ProtocolHandler struct {
	analyzer *services.TCPAnalyzer
}

func NewProtocolHandler() *ProtocolHandler {
	return &ProtocolHandler{
		analyzer: services.NewTCPAnalyzer(),
	}
}

func (h *ProtocolHandler) AnalyzeFlow(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Sample controlled protocol telemetry stream (Simulating TN-001)
	packets := []entities.PacketMetadata{
		{PacketID: "PKT-1", Timestamp: time.Now(), Protocol: entities.ProtocolTCP, SrcIP: "10.10.1.104", SrcPort: 54102, DstIP: "104.21.55.10", DstPort: 443, Length: 1420, TCPFlags: "ACK", RTTMillis: 18.2, IsRetransmit: false},
		{PacketID: "PKT-2", Timestamp: time.Now(), Protocol: entities.ProtocolTCP, SrcIP: "10.10.1.104", SrcPort: 54102, DstIP: "104.21.55.10", DstPort: 443, Length: 1420, TCPFlags: "ACK, DUP-ACK#1", RTTMillis: 180.5, IsRetransmit: false, IsDuplicateAck: true},
		{PacketID: "PKT-3", Timestamp: time.Now(), Protocol: entities.ProtocolTCP, SrcIP: "10.10.1.104", SrcPort: 54102, DstIP: "104.21.55.10", DstPort: 443, Length: 1420, TCPFlags: "ACK, DUP-ACK#2", RTTMillis: 220.0, IsRetransmit: false, IsDuplicateAck: true},
		{PacketID: "PKT-4", Timestamp: time.Now(), Protocol: entities.ProtocolTCP, SrcIP: "10.10.1.104", SrcPort: 54102, DstIP: "104.21.55.10", DstPort: 443, Length: 1420, TCPFlags: "ACK, DUP-ACK#3", RTTMillis: 295.0, IsRetransmit: false, IsDuplicateAck: true},
		{PacketID: "PKT-5", Timestamp: time.Now(), Protocol: entities.ProtocolTCP, SrcIP: "10.10.1.104", SrcPort: 54102, DstIP: "104.21.55.10", DstPort: 443, Length: 1420, TCPFlags: "PSH, ACK", RTTMillis: 298.0, IsRetransmit: true},
	}

	summary := h.analyzer.AnalyzeStream(packets)
	json.NewEncoder(w).Encode(summary)
}

func (h *ProtocolHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"service":"protocol-intelligence","engine":"E02","status":"OPERATIONAL","supported_protocols":["TCP","UDP","GTP-U","DNS","TLS","SIP","HTTP"]}`))
}
