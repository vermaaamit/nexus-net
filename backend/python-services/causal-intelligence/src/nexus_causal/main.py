from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from datetime import datetime
from nexus_causal.application.causal_service import CCCICausalService

app = FastAPI(title="NEXUS-NET CCCI Causal Intelligence API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

service = CCCICausalService()

@app.get("/api/v1/causal/health")
def health():
    return {
        "engine": "E05_Causal_Intelligence",
        "algorithm": "CCCI-DAG-Bayesian-v1.4",
        "status": "OPERATIONAL",
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.get("/api/v1/causal/analyze-incident")
def analyze_incident(incident_id: str = "INC-2026-9041"):
    return service.run_investigation(incident_id)

@app.get("/api/v1/causal/evaluate-hypotheses")
def evaluate_hypotheses(incident_id: str = "INC-2026-9041"):
    report = service.run_investigation(incident_id)
    return report.evaluated_hypotheses
