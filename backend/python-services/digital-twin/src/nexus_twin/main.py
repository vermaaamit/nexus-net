from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from datetime import datetime

from nexus_twin.algorithms.what_if_simulator import WhatIfSimulator

app = FastAPI(title="NEXUS-NET Network Digital Twin API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

class WhatIfRequest(BaseModel):
    action_type: str = "FLOW_REBALANCE"
    divert_ratio: float = 0.40

@app.get("/api/v1/health")
def health():
    return {
        "service": "digital-twin",
        "engine": "E08",
        "status": "OPERATIONAL",
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.get("/api/v1/twin/topology")
def get_topology():
    return WhatIfSimulator.get_baseline_topology()

@app.post("/api/v1/twin/simulate-what-if")
def simulate_what_if(req: WhatIfRequest):
    return WhatIfSimulator.simulate_what_if_rebalance(req.action_type, req.divert_ratio)
