package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nexus-net/correlation-engine/internal/domain/entities"
	"github.com/nexus-net/correlation-engine/internal/domain/services"
)

type CorrelationHandler struct {
	correlator *services.SlidingWindowCorrelator
}

func NewCorrelationHandler() *CorrelationHandler {
	return &CorrelationHandler{
		correlator: services.NewSlidingWindowCorrelator(30 * time.Second),
	}
}

func (h *CorrelationHandler) GetIncidents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	now := time.Now()
	// Multi-layer events simulating TN-001 scenario sequence
	rawEvents := []entities.TelemetryEvent{
		{
			EventID: "EVT-01", Timestamp: now.Add(-4 * time.Second), Domain: entities.DomainL1Physical,
			SourceNode: "gNodeB-104", EventType: "RF_METRIC_REPORT", Severity: "INFO",
			MetricKey: "SINR_DB", MetricValue: 28.5, RawEvidence: "SINR nominal at 28.5dB (256-QAM)",
		},
		{
			EventID: "EVT-02", Timestamp: now.Add(-3 * time.Second), Domain: entities.DomainL3Network,
			SourceNode: "UPF-EDGE-01", EventType: "BUFFER_OVERRUN", Severity: "CRITICAL",
			MetricKey: "N3_DROP_RATE_PCT", MetricValue: 6.24, RawEvidence: "Hardware ring buffer rx_dropped count: 62410 pkts/s",
		},
		{
			EventID: "EVT-03", Timestamp: now.Add(-2 * time.Second), Domain: entities.DomainL4Transport,
			SourceNode: "10.10.1.104:54102", EventType: "TCP_DUP_ACK_BURST", Severity: "WARNING",
			MetricKey: "RETRANSMISSION_PCT", MetricValue: 8.42, RawEvidence: "Triple duplicate ACK frames detected; cwnd reduced to 4KB",
		},
		{
			EventID: "EVT-04", Timestamp: now.Add(-1 * time.Second), Domain: entities.DomainL7Application,
			SourceNode: "192.168.10.45", EventType: "HTTP_LATENCY_SPIKE", Severity: "WARNING",
			MetricKey: "TTFB_MS", MetricValue: 310.0, RawEvidence: "HTTP GET response delayed (+280ms delta)",
		},
	}

	incidents := h.correlator.CorrelateEvents(rawEvents)
	json.NewEncoder(w).Encode(incidents)
}

func (h *CorrelationHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"service":"correlation-engine","engine":"E04","status":"OPERATIONAL","window_size":"30s"}`))
}
