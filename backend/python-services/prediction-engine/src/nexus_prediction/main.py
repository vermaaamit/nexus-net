from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import List
from datetime import datetime

from nexus_prediction.algorithms.time_series_forecaster import TimeSeriesDegradationForecaster
from nexus_prediction.domain.sla_manager import SLAManager

app = FastAPI(title="NEXUS-NET Predictive & SLA Intelligence API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

sla_manager = SLAManager()

class ForecastRequest(BaseModel):
    metric_name: str = "UPF_N3_BUFFER_OCCUPANCY"
    current_value: float = 78.4
    historical_series: List[float] = [52.0, 56.5, 61.2, 67.0, 72.8, 78.4]
    threshold: float = 95.0

@app.get("/api/v1/health")
def health():
    return {
        "service": "prediction-engine",
        "engines": ["E07_Predictive_Intelligence", "E11_SLA_Intelligence"],
        "status": "OPERATIONAL",
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.post("/api/v1/predict/degradation")
def predict_degradation(req: ForecastRequest):
    return TimeSeriesDegradationForecaster.forecast_breach(
        metric_name=req.metric_name,
        current_value=req.current_value,
        historical_series=req.historical_series,
        threshold=req.threshold
    )

@app.get("/api/v1/sla/status")
def get_sla_status(availability: float = 99.982, latency: float = 16.4):
    return sla_manager.evaluate_contract_sla(availability, latency)
