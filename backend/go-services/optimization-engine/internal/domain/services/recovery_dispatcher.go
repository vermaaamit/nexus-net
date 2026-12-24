package services

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/nexus-net/optimization-engine/internal/domain/entities"
)

// RecoveryDispatcher manages governed closed-loop recovery proposals (INV-04)
type RecoveryDispatcher struct{}

func NewRecoveryDispatcher() *RecoveryDispatcher {
	return &RecoveryDispatcher{}
}

func (d *RecoveryDispatcher) GetCandidateAction(incidentID string) entities.RemediationAction {
	return entities.RemediationAction{
		ActionID:           "ACT-7712",
		IncidentID:         incidentID,
		Title:              "Dynamic N3 Buffer Resizing & QoS Flow Rebalance to UPF-EDGE-02",
		TargetNode:         "UPF-EDGE-01",
		TargetInterface:    "n3_eth1 (GTP-U)",
		SecondaryRouteNode: "UPF-EDGE-02",
		RiskScore:          entities.RiskLow,
		BlastRadiusScope:   "Restricted to gNB-104 Subnet (Zero Core Impact)",
		ExpectedBenefit:    "TCP Retransmission < 0.9%, RTT Latency restored to 16.4ms",
		ReversibilitySecs:  30,
		Status:             entities.StateAwaitingApproval,
		ProposedAt:         time.Now(),
	}
}

func (d *RecoveryDispatcher) AuthorizeAndExecute(actionID string, operator string) (entities.RemediationAction, error) {
	action := d.GetCandidateAction("INC-2026-9041")
	action.ActionID = actionID
	action.ApprovedBy = operator
	action.ApprovedAt = time.Now()
	action.Status = entities.StateCompleted

	// Generate Cryptographic Execution Digest for Audit Trail
	digestPayload := fmt.Sprintf("%s:%s:%s:%s", action.ActionID, operator, action.TargetNode, action.ApprovedAt.Format(time.RFC3339))
	hash := sha256.Sum256([]byte(digestPayload))
	action.ExecutionDigest = fmt.Sprintf("%x", hash)

	return action, nil
}
