package entities

import "time"

// VendorBrand identifies telecom equipment and cloud vendors
type VendorBrand string

const (
	VendorEricsson VendorBrand = "ERICSSON"
	VendorNokia    VendorBrand = "NOKIA"
	VendorHuawei   VendorBrand = "HUAWEI"
	VendorOpen5GS  VendorBrand = "OPEN5GS"
	VendorCisco    VendorBrand = "CISCO"
)

// VendorCanonicalEvent represents the normalized common schema (INV-05)
type VendorCanonicalEvent struct {
	EventID        string      `json:"event_id"`
	TenantID       string      `json:"tenant_id"`
	OriginalVendor VendorBrand `json:"original_vendor"`
	RawEventCode   string      `json:"raw_event_code"`
	StandardLayer  string      `json:"standard_layer"`
	NodeIdentifier string      `json:"node_identifier"`
	CellID         string      `json:"cell_id,omitempty"`
	NormalizedMetric string    `json:"normalized_metric"`
	MetricValue    float64     `json:"metric_value"`
	Timestamp      time.Time   `json:"timestamp"`
	Classification string      `json:"classification"` // CONFIDENTIAL, OPERATIONAL
}

// CAMARAQoDRequest represents GSMA Open Gateway Quality-on-Demand API
type CAMARAQoDRequest struct {
	DeviceIPv4     string `json:"device_ipv4"`
	AppServerIPv4  string `json:"app_server_ipv4"`
	Profile        string `json:"profile"` // e.g. "QOS_L_LATENCY", "QOS_E_MBB"
	DurationSecs   int    `json:"duration_seconds"`
}

// CAMARAQoDSession represents the provisioned dynamic QoS session
type CAMARAQoDSession struct {
	SessionID   string    `json:"session_id"`
	DeviceIPv4  string    `json:"device_ipv4"`
	Profile     string    `json:"profile"`
	Status      string    `json:"status"` // ACTIVE, EXPIRED, TERMINATED
	ExpiresAt   time.Time `json:"expires_at"`
	QosFlowID   int       `json:"qos_flow_id"`
}
