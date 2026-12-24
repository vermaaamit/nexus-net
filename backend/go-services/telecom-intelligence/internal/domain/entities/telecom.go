package entities

import "time"

// NetworkFunctionType identifies 3GPP 5G Core and RAN functions
type NetworkFunctionType string

const (
	NFTypeGNodeB NetworkFunctionType = "gNodeB"
	NFTypeAMF    NetworkFunctionType = "AMF"
	NFTypeSMF    NetworkFunctionType = "SMF"
	NFTypeUPF    NetworkFunctionType = "UPF"
	NFTypeAUSF   NetworkFunctionType = "AUSF"
	NFTypeUDM    NetworkFunctionType = "UDM"
)

// TelecomKPI represents normalized 3GPP performance management counters
type TelecomKPI struct {
	Timestamp         time.Time           `json:"timestamp"`
	NodeID            string              `json:"node_id"`
	NodeType          NetworkFunctionType `json:"node_type"`
	CellID            string              `json:"cell_id,omitempty"`
	SliceID           string              `json:"slice_id,omitempty"` // e.g. eMBB, URLLC
	SINRDb            float64             `json:"sinr_db"`
	RSRPDbm           float64             `json:"rsrp_dbm"`
	PRBUtilizationPct float64             `json:"prb_utilization_pct"`
	ActiveBearers     int64               `json:"active_bearers"`
	N3IngressThroughputMbps float64       `json:"n3_ingress_throughput_mbps"`
	N3BufferOccupancyPct    float64       `json:"n3_buffer_occupancy_pct"`
	N3PacketDropRatePct     float64       `json:"n3_packet_drop_rate_pct"`
	HealthStatus      string              `json:"health_status"` // NOMINAL, WARNING, CRITICAL
}

// TelecomAlarm represents 3GPP fault management alarm
type TelecomAlarm struct {
	AlarmID     string              `json:"alarm_id"`
	NodeID      string              `json:"node_id"`
	NodeType    NetworkFunctionType `json:"node_type"`
	Severity    string              `json:"severity"` // CRITICAL, MAJOR, MINOR, WARNING
	AlarmText   string              `json:"alarm_text"`
	RaisedAt    time.Time           `json:"raised_at"`
	ProbableCause string            `json:"probable_cause"`
}
