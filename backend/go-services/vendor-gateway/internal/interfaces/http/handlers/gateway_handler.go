package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/nexus-net/vendor-gateway/internal/domain/entities"
	"github.com/nexus-net/vendor-gateway/internal/domain/services"
)

type GatewayHandler struct {
	normalizer *services.VendorNormalizer
}

func NewGatewayHandler() *GatewayHandler {
	return &GatewayHandler{
		normalizer: services.NewVendorNormalizer(),
	}
}

type NormalizeRequest struct {
	Vendor  entities.VendorBrand `json:"vendor"`
	RawCode string               `json:"raw_code"`
	RawVal  float64              `json:"raw_val"`
	Node    string               `json:"node"`
}

func (h *GatewayHandler) NormalizeMetric(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req NormalizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Vendor = entities.VendorEricsson
		req.RawCode = "pmRadioThpVolDl"
		req.RawVal = 1042.0
		req.Node = "gNB-104"
	}

	res := h.normalizer.NormalizeVendorMetric(req.Vendor, req.RawCode, req.RawVal, req.Node)
	json.NewEncoder(w).Encode(res)
}

func (h *GatewayHandler) ProvisionCAMARA(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	var req entities.CAMARAQoDRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.DeviceIPv4 = "192.168.10.45"
		req.AppServerIPv4 = "104.21.55.10"
		req.Profile = "QOS_L_LATENCY"
		req.DurationSecs = 3600
	}

	session := h.normalizer.ProvisionCAMARAQoD(req)
	json.NewEncoder(w).Encode(session)
}

func (h *GatewayHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"service":"vendor-gateway","engine":"E01_E03","status":"OPERATIONAL","supported_vendors":["ERICSSON","NOKIA","HUAWEI","OPEN5GS","CISCO"],"camara_standard":"GSMA-OpenGateway-v0.9"}`))
}
