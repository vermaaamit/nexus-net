from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import Dict
from datetime import datetime

from nexus_quality.algorithms.itu_e_model import ITUEModelCalculator
from nexus_quality.algorithms.quality_verifier import QualityVerificationEngine

app = FastAPI(title="NEXUS-NET Communication Quality Intelligence API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

class MOSRequest(BaseModel):
    delay_ms: float = 25.0
    packet_loss_pct: float = 0.2
    jitter_ms: float = 4.5

class VerificationRequest(BaseModel):
    action_id: str = "ACT-7712"
    before_metrics: Dict[str, float] = {
        "tcp_retransmission_pct": 8.42,
        "latency_rtt_ms": 298.0,
        "packet_drop_pct": 6.24
    }
    after_metrics: Dict[str, float] = {
        "tcp_retransmission_pct": 0.78,
        "latency_rtt_ms": 16.4,
        "packet_drop_pct": 0.01
    }

@app.get("/api/v1/health")
def health():
    return {
        "service": "quality-analytics",
        "engine": "E06",
        "status": "OPERATIONAL",
        "supported_models": ["ITU-T-G.107-E-Model", "INV-06-Quality-Verifier"],
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.post("/api/v1/quality/calculate-mos")
def calculate_mos(req: MOSRequest):
    return ITUEModelCalculator.evaluate_voice_stream(req.delay_ms, req.packet_loss_pct, req.jitter_ms)

@app.post("/api/v1/quality/verify-action")
def verify_action(req: VerificationRequest):
    return QualityVerificationEngine.verify_remediation(req.before_metrics, req.after_metrics)
