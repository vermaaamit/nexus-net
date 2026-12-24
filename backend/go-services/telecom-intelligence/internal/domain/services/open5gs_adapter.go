package services

import (
	"github.com/nexus-net/telecom-intelligence/internal/domain/entities"
)

// Open5GSAdapter normalizes Open5GS / 3GPP lab metrics
type Open5GSAdapter struct{}

func NewOpen5GSAdapter() *Open5GSAdapter {
	return &Open5GSAdapter{}
}

func (a *Open5GSAdapter) EvaluateUPFHealth(kpi entities.TelecomKPI) (string, []entities.TelecomAlarm) {
	var alarms []entities.TelecomAlarm

	if kpi.N3BufferOccupancyPct > 90.0 || kpi.N3PacketDropRatePct > 1.0 {
		alarms = append(alarms, entities.TelecomAlarm{
			AlarmID:       "ALM-5G-UPF-9041",
			NodeID:        kpi.NodeID,
			NodeType:      entities.NFTypeUPF,
			Severity:      "CRITICAL",
			AlarmText:     "UPF N3 Ingress Buffer Queue Overflow (Ring Exhaustion)",
			RaisedAt:      kpi.Timestamp,
			ProbableCause: "GTP-U Microburst Exceeding Hardware Ring Buffers",
		})
		return "CRITICAL", alarms
	}

	if kpi.N3BufferOccupancyPct > 70.0 {
		return "WARNING", alarms
	}

	return "NOMINAL", alarms
}
