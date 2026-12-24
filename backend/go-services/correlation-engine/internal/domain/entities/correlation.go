package entities

import "time"

// LayerDomain identifies the OSI/3GPP architectural domain
type LayerDomain string

const (
	DomainL1Physical    LayerDomain = "L1_PHYSICAL_RF"
	DomainL2DataLink    LayerDomain = "L2_DATA_LINK"
	DomainL3Network     LayerDomain = "L3_NETWORK_CORE"
	DomainL4Transport   LayerDomain = "L4_TRANSPORT"
	DomainL5Session     LayerDomain = "L5_SESSION"
	DomainL6Presentation LayerDomain = "L6_PRESENTATION"
	DomainL7Application LayerDomain = "L7_APPLICATION"
)

// TelemetryEvent represents a timestamped observation from any domain
type TelemetryEvent struct {
	EventID     string      `json:"event_id"`
	Timestamp   time.Time   `json:"timestamp"`
	Domain      LayerDomain `json:"domain"`
	SourceNode  string      `json:"source_node"`
	EventType   string      `json:"event_type"`
	Severity    string      `json:"severity"` // INFO, WARNING, CRITICAL
	MetricKey   string      `json:"metric_key"`
	MetricValue float64     `json:"metric_value"`
	RawEvidence string      `json:"raw_evidence"`
}

// CorrelatedIncident represents cross-layer grouped findings
type CorrelatedIncident struct {
	IncidentID          string           `json:"incident_id"`
	Title               string           `json:"title"`
	StartTime           time.Time        `json:"start_time"`
	EndTime             time.Time        `json:"end_time"`
	CorrelationWindowMs int64            `json:"correlation_window_ms"`
	PrimarySymptom      string           `json:"primary_symptom"`
	OriginDomain        LayerDomain      `json:"origin_domain"`
	RelatedEvents       []TelemetryEvent `json:"related_events"`
	DeduplicatedCount   int              `json:"deduplicated_count"`
	CrossLayerBreadth   int              `json:"cross_layer_breadth"` // number of affected layers
}
