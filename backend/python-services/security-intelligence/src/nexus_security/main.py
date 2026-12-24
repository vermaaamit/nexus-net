from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import List
from datetime import datetime

from nexus_security.algorithms.telecom_threat_detector import TelecomThreatDetector
from nexus_security.domain.threat_models import SecurityThreatAlert

app = FastAPI(title="NEXUS-NET Telecom Security Intelligence API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

class TrafficInspectionRequest(BaseModel):
    teid_count: int = 1820
    invalid_teids: int = 420
    ingress_pps: int = 540000

@app.get("/api/v1/health")
def health():
    return {
        "service": "security-intelligence",
        "engine": "E10",
        "status": "OPERATIONAL",
        "threat_models_active": ["GTP-U-Injection", "PFCP-Hijack", "DDoS-N6-Mitigation"],
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.get("/api/v1/security/threats")
def get_threats():
    # Return current active threats
    return TelecomThreatDetector.inspect_gtp_traffic(teid_count=1820, invalid_teids=420, ingress_pps=540000)

@app.post("/api/v1/security/analyze-traffic")
def analyze_traffic(req: TrafficInspectionRequest):
    return TelecomThreatDetector.inspect_gtp_traffic(req.teid_count, req.invalid_teids, req.ingress_pps)
