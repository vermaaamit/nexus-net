from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from datetime import datetime

from nexus_assistant.domain.assistant_models import AssistantQuery, AssistantResponse
from nexus_assistant.services.telecom_copilot import TelecomCopilotService

app = FastAPI(title="NEXUS-NET AI Telecom Assistant API", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

@app.get("/api/v1/health")
def health():
    return {
        "service": "ai-assistant",
        "engine": "E12",
        "status": "OPERATIONAL",
        "hallucination_guard": "STRICT_EVIDENCE_GROUNDED",
        "timestamp": datetime.utcnow().isoformat() + "Z"
    }

@app.post("/api/v1/assistant/query", response_model=AssistantResponse)
def query_assistant(req: AssistantQuery):
    return TelecomCopilotService.answer_query(req.query, req.incident_id)
