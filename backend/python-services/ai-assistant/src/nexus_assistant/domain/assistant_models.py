from pydantic import BaseModel
from typing import List, Optional
from datetime import datetime

class AssistantQuery(BaseModel):
    query: str
    incident_id: Optional[str] = "INC-2026-9041"
    operator_role: Optional[str] = "Tier-3 Lead NetOps"

class CitedEvidence(BaseModel):
    layer: str
    source_node: str
    metric: str
    value: str
    verification_status: str

class AssistantResponse(BaseModel):
    answer: str
    confidence_score: float
    cited_evidence: List[CitedEvidence]
    recommended_action_id: Optional[str] = None
    spec_reference: Optional[str] = None
    timestamp: datetime = datetime.utcnow()
