from pydantic import BaseModel, Field
from typing import List, Optional, Dict
from enum import Enum
from datetime import datetime

class EvidenceType(str, Enum):
    OBSERVED_FACT = "OBSERVED_FACT"
    INFERRED_HYPOTHESIS = "INFERRED_HYPOTHESIS"

class EvidenceItem(BaseModel):
    layer: str
    component: str
    metric: str
    observed_value: str
    baseline_value: str
    evidence_type: EvidenceType
    timestamp: datetime = Field(default_factory=datetime.utcnow)

class HypothesisEvaluation(BaseModel):
    hypothesis_id: str
    title: str
    domain: str
    verdict: str  # CONFIRMED_ROOT_CAUSE, SECONDARY_SYMPTOM, DISCARDED
    refuting_evidence: Optional[str] = None
    supporting_evidence: Optional[str] = None

class RootCauseReport(BaseModel):
    incident_id: str
    root_cause_node: str
    root_cause_layer: str
    root_cause_description: str
    confidence_score: float
    uncertainty_margin: float
    causal_propagation_chain: List[str]
    empirical_evidence: List[EvidenceItem]
    evaluated_hypotheses: List[HypothesisEvaluation]
    timestamp: datetime = Field(default_factory=datetime.utcnow)
