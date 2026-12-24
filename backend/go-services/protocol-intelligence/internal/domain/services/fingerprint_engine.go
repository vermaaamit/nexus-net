package services

import (
	"crypto/sha256"
	"fmt"
	"github.com/nexus-net/protocol-intelligence/internal/domain/entities"
)

// CrossLayerFingerprint represents a normalized multi-layer communication signature (COMP-01 / INV-01)
type CrossLayerFingerprint struct {
	FingerprintHash string `json:"fingerprint_hash"`
	FailureClass    string `json:"failure_class"`
	LayerMask       string `json:"layer_mask"`
	Signature       string `json:"signature"`
}

// FingerprintEngine generates normalized cross-layer fingerprints from multi-domain telemetry
type FingerprintEngine struct{}

func NewFingerprintEngine() *FingerprintEngine {
	return &FingerprintEngine{}
}

// GenerateFingerprint constructs a deterministic cross-layer fingerprint
func (e *FingerprintEngine) GenerateFingerprint(flow entities.FlowSummary, rfSinr float64, upfDrops float64) CrossLayerFingerprint {
	layerMask := "L1:OK|L2:OK|L3:DEGRADED|L4:CRITICAL|L7:AFFECTED"
	failureClass := "CORE_BUFFER_EXHAUSTION_WITH_TCP_COLLAPSE"

	if flow.RetransmissionRate < 1.5 && upfDrops < 0.1 {
		layerMask = "L1:OK|L2:OK|L3:OK|L4:OK|L7:OK"
		failureClass = "NOMINAL_COMMUNICATION"
	}

	rawString := fmt.Sprintf("FLOW:%s|PROTO:%s|RETRANS:%.2f|SINR:%.1f|UPF_DROP:%.2f|MASK:%s",
		flow.FlowID, flow.Protocol, flow.RetransmissionRate, rfSinr, upfDrops, layerMask)

	hash := sha256.Sum256([]byte(rawString))
	hashHex := fmt.Sprintf("%x", hash)

	return CrossLayerFingerprint{
		FingerprintHash: hashHex,
		FailureClass:    failureClass,
		LayerMask:       layerMask,
		Signature:       rawString,
	}
}
