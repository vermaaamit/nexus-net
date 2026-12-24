package services

import (
	"crypto/rand"
	"fmt"
	"time"

	"github.com/nexus-net/vendor-gateway/internal/domain/entities"
)

// VendorNormalizer maps multi-vendor telemetry into the NEXUS Canonical Data Model (INV-05)
type VendorNormalizer struct{}

func NewVendorNormalizer() *VendorNormalizer {
	return &VendorNormalizer{}
}

func (n *VendorNormalizer) NormalizeVendorMetric(vendor entities.VendorBrand, rawCode string, rawVal float64, node string) entities.VendorCanonicalEvent {
	standardLayer := "L3_NETWORK"
	normalizedMetric := "THROUGHPUT_MBPS"

	// Cross-vendor semantic translation
	switch vendor {
	case entities.VendorEricsson:
		if rawCode == "pmRadioThpVolDl" {
			standardLayer = "L1_PHYSICAL_RF"
			normalizedMetric = "RADIO_DOWNLINK_VOLUME"
		}
	case entities.VendorNokia:
		if rawCode == "M51125C0" { // Nokia RSRP counter
			standardLayer = "L1_PHYSICAL_RF"
			normalizedMetric = "RSRP_DBM"
		}
	case entities.VendorCisco:
		if rawCode == "ifOutDiscards" {
			standardLayer = "L2_DATA_LINK"
			normalizedMetric = "INTERFACE_PACKET_DROPS"
		}
	case entities.VendorOpen5GS:
		if rawCode == "upf_n3_ring_drop" {
			standardLayer = "L3_NETWORK_CORE"
			normalizedMetric = "UPF_N3_BUFFER_DROPS"
		}
	}

	return entities.VendorCanonicalEvent{
		EventID:          fmt.Sprintf("CANON-%d", time.Now().UnixNano()%100000),
		TenantID:         "TENANT-TELCO-GLOBAL-01",
		OriginalVendor:   vendor,
		RawEventCode:     rawCode,
		StandardLayer:    standardLayer,
		NodeIdentifier:   node,
		NormalizedMetric: normalizedMetric,
		MetricValue:      rawVal,
		Timestamp:        time.Now(),
		Classification:   "OPERATIONAL",
	}
}

func (n *VendorNormalizer) ProvisionCAMARAQoD(req entities.CAMARAQoDRequest) entities.CAMARAQoDSession {
	b := make([]byte, 4)
	rand.Read(b)
	sessID := fmt.Sprintf("qod-sess-%x", b)

	return entities.CAMARAQoDSession{
		SessionID:  sessID,
		DeviceIPv4: req.DeviceIPv4,
		Profile:    req.Profile,
		Status:     "ACTIVE",
		ExpiresAt:  time.Now().Add(time.Duration(req.DurationSecs) * time.Second),
		QosFlowID:  7, // 5QI = 7 for low-latency media
	}
}
