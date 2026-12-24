from pydantic import BaseModel
from typing import List, Dict, Optional
from enum import Enum

class NodeType(str, Enum):
    UE_GROUP = "UE_GROUP"
    GNODEB = "GNODEB"
    TRANSPORT_ROUTER = "TRANSPORT_ROUTER"
    CORE_AMF_SMF = "CORE_AMF_SMF"
    CORE_UPF = "CORE_UPF"
    EDGE_SERVICE = "EDGE_SERVICE"
    INTERNET_GATEWAY = "INTERNET_GATEWAY"

class VirtualNode(BaseModel):
    node_id: str
    name: str
    node_type: NodeType
    capacity_mbps: float
    current_load_mbps: float
    buffer_occupancy_pct: float
    health_status: str # HEALTHY, DEGRADED, FAILED

class VirtualLink(BaseModel):
    link_id: str
    source_node: str
    target_node: str
    interface: str
    capacity_mbps: float
    current_load_mbps: float
    packet_drop_pct: float
    latency_ms: float

class DigitalTwinTopology(BaseModel):
    topology_id: str
    site: str
    nodes: List[VirtualNode]
    links: List[VirtualLink]
