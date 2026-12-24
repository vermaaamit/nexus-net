package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nexus-net/telecom-intelligence/internal/domain/entities"
	"github.com/nexus-net/telecom-intelligence/internal/domain/services"
)

type TelecomHandler struct {
	adapter *services.Open5GSAdapter
}

func NewTelecomHandler() *TelecomHandler {
	return &TelecomHandler{
		adapter: services.NewOpen5GSAdapter(),
	}
}

func (h *TelecomHandler) GetKPIs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Current 5G UPF Telemetry Snapshot (TN-001 Scenario Condition)
	upfKpi := entities.TelecomKPI{
		Timestamp:               time.Now(),
		NodeID:                  "UPF-EDGE-01",
		NodeType:                entities.NFTypeUPF,
		SliceID:                 "slice-embb-01",
		SINRDb:                  28.5,
		RSRPDbm:                 -82.0,
		PRBUtilizationPct:       48.2,
		ActiveBearers:           1820,
		N3IngressThroughputMbps: 1940.5,
		N3BufferOccupancyPct:    98.4,
		N3PacketDropRatePct:     6.24,
		HealthStatus:            "CRITICAL",
	}

	status, alarms := h.adapter.EvaluateUPFHealth(upfKpi)
	upfKpi.HealthStatus = status

	resp := map[string]interface{}{
		"source":        "Open5GS Lab (v2.6.4)",
		"kpi":           upfKpi,
		"active_alarms": alarms,
	}

	json.NewEncoder(w).Encode(resp)
}

func (h *TelecomHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"service":"telecom-intelligence","engine":"E03","status":"OPERATIONAL","connected_lab":"Open5GS-v2.6.4"}`))
}
