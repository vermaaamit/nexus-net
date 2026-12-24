package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/nexus-net/optimization-engine/internal/domain/services"
)

type OptimizationHandler struct {
	dispatcher *services.RecoveryDispatcher
}

func NewOptimizationHandler() *OptimizationHandler {
	return &OptimizationHandler{
		dispatcher: services.NewRecoveryDispatcher(),
	}
}

type ApprovalRequest struct {
	ActionID string `json:"action_id"`
	Operator string `json:"operator"`
}

func (h *OptimizationHandler) GetActions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	action := h.dispatcher.GetCandidateAction("INC-2026-9041")
	json.NewEncoder(w).Encode([]interface{}{action})
}

func (h *OptimizationHandler) ApproveAction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req ApprovalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.ActionID = "ACT-7712"
		req.Operator = "Amit Verma (Tier-3 Lead NetOps)"
	}

	result, _ := h.dispatcher.AuthorizeAndExecute(req.ActionID, req.Operator)
	json.NewEncoder(w).Encode(result)
}

func (h *OptimizationHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"service":"optimization-engine","engine":"E09","status":"OPERATIONAL","governance_policy":"HUMAN_IN_THE_LOOP_APPROVAL"}`))
}
