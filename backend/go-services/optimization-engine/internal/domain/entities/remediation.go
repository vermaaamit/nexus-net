package entities

import "time"

// ActionState tracks the lifecycle of an optimization proposal
type ActionState string

const (
	StateProposed        ActionState = "PROPOSED"
	StateDryRunPassed    ActionState = "DRY_RUN_PASSED"
	StateAwaitingApproval ActionState = "AWAITING_APPROVAL"
	StateApproved        ActionState = "APPROVED"
	StateExecuting       ActionState = "EXECUTING"
	StateCompleted       ActionState = "COMPLETED_VERIFIED"
	StateRolledBack      ActionState = "ROLLED_BACK"
)

type RiskLevel string

const (
	RiskLow      RiskLevel = "LOW"
	RiskModerate RiskLevel = "MODERATE"
	RiskHigh     RiskLevel = "HIGH"
)

// RemediationAction represents an authorized network recovery procedure (INV-04)
type RemediationAction struct {
	ActionID           string      `json:"action_id"`
	IncidentID         string      `json:"incident_id"`
	Title              string      `json:"title"`
	TargetNode         string      `json:"target_node"`
	TargetInterface    string      `json:"target_interface"`
	SecondaryRouteNode string      `json:"secondary_route_node"`
	RiskScore          RiskLevel   `json:"risk_score"`
	BlastRadiusScope   string      `json:"blast_radius_scope"`
	ExpectedBenefit    string      `json:"expected_benefit"`
	ReversibilitySecs  int         `json:"reversibility_secs"` // Rollback threshold
	Status             ActionState `json:"status"`
	ProposedAt         time.Time   `json:"proposed_at"`
	ApprovedBy         string      `json:"approved_by,omitempty"`
	ApprovedAt         time.Time   `json:"approved_at,omitempty"`
	ExecutionDigest    string      `json:"execution_digest,omitempty"`
}
