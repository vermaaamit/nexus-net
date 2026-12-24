from pydantic import BaseModel
from typing import List, Optional
from enum import Enum
from datetime import datetime

class ThreatSeverity(str, Enum):
    INFO = "INFO"
    LOW = "LOW"
    MEDIUM = "MEDIUM"
    HIGH = "HIGH"
    CRITICAL = "CRITICAL"

class ThreatCategory(str, Enum):
    GTP_TEID_INJECTION = "GTP_TEID_INJECTION"
    PFCP_SESSION_HIJACK = "PFCP_SESSION_HIJACK"
    AMF_REGISTRATION_FLOOD = "AMF_REGISTRATION_FLOOD"
    ROGUE_BASE_STATION = "ROGUE_BASE_STATION"
    DDOS_N6_TARGETED = "DDOS_N6_TARGETED"

class SecurityThreatAlert(BaseModel):
    alert_id: str
    category: ThreatCategory
    severity: ThreatSeverity
    target_function: str # e.g. UPF-EDGE-01, AMF-01
    source_ip: str
    affected_slice: Optional[str] = None
    description: str
    evidence_payload: str
    mitigation_strategy: str
    timestamp: datetime = datetime.utcnow()
