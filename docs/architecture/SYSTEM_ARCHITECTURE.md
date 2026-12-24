# NEXUS-NET System Architecture Specification
**Architecture Style:** Clean / Hexagonal Monorepo Architecture  
**Version:** 1.0.0  
**Target Environments:** On-Premises Bare-Metal, AWS/GCP Private Cloud, Hybrid Edge K8s  

---

## 1. High-Level Architecture Diagram

```
+-----------------------------------------------------------------------------------+
|                           NEXUS-NET CONTROL CENTER                                |
|        (Light Executive Header, Full-View Multi-Layer Interactive Console)        |
+-----------------------------------------------------------------------------------+
                                        |  REST / OpenAPI 3.0 / WebSocket Telemetry
                                        v
+-----------------------------------------------------------------------------------+
|                          API GATEWAY & SECURITY ENVOY                             |
|         Keycloak OIDC Authentication, RBAC, Rate-Limiting, Audit Access Log       |
+-----------------------------------------------------------------------------------+
        |                                       |                           |
        v                                       v                           v
+-----------------------+           +-----------------------+   +-----------------------+
|  GO-SERVICE: GATEWAY  |           | GO-SERVICE: PROTOCOL  |   | GO-SERVICE: TELECOM   |
| Real-time Telemetry,  |           | Deep PCAP Parser,     |   | Open5GS / srsRAN /    |
| eBPF, IPFIX, Kafka    |           | TCP, DNS, HTTP, SIP   |   | 3GPP KPI Ingestion    |
+-----------------------+           +-----------------------+   +-----------------------+
        |                                       |                           |
        +-------------------+-------------------+---------------------------+
                            | Apache Kafka Event Bus (nexus.events.v1)
                            v
+-----------------------------------------------------------------------------------+
|               PYTHON-SERVICES: CCCI CAUSAL & PREDICTION ENGINES                   |
|   Cross-Layer Correlation (E04), Causal Dependency Graph (E05), Quality (E06)     |
+-----------------------------------------------------------------------------------+
        |                                       |                           |
        v                                       v                           v
+-----------------------+           +-----------------------+   +-----------------------+
|   TIMESCALE / POSTGRES|           |     REDIS CLUSTER     |   |   AUDIT & COMPLIANCE  |
| Time-Series KPIs,     |           | Low-Latency Caching & |   | Immutable Cryptographic|
| Relational Entities   |           | Fast Session State    |   | Action & Decision Log |
+-----------------------+           +-----------------------+   +-----------------------+
```

---

## 2. The 12 Logical Product Engines
- **E01 Network Data Gateway:** Multi-protocol collector for packet metadata, sFlow, IPFIX, and 3GPP PM/FM files.
- **E02 Protocol Intelligence:** Deep state machine for TCP (retransmissions, cwnd collapse), DNS latency, TLS handshakes, SIP dialogs, and RTP jitter.
- **E03 Telecom Network Intelligence:** Ingestion of 3GPP 4G/5G metrics (RSRP, RSRQ, SINR, PRB usage, UPF N3/N6 drops).
- **E04 Cross-Layer Correlation:** Temporal sliding-window correlator linking L1/L2 radio alarms to L4 transport and L7 user experience.
- **E05 Causal Intelligence (CCCI):** Directed Acyclic Graph (DAG) causal inference model identifying true root cause vs symptoms.
- **E06 Communication Quality:** Real-time computation of MOS (Mean Opinion Score), video buffer health, and latency percentiles.
- **E07 Predictive Intelligence:** Prophet/LSTM-based time-series forecasting for threshold breach warnings.
- **E08 Network Digital Twin:** Topology graph simulation and what-if routing/QoS evaluation.
- **E09 Autonomous Optimization:** Governed remediation dispatcher with approval gates and automated rollbacks.
- **E10 Security Intelligence:** Signalling anomaly detection, GTP tunnel injection detection, and DDoS mitigation.
- **E11 SLA Intelligence:** Dynamic contract and SLA budget tracking with degradation alerting.
- **E12 AI Telecom Assistant:** Contextual LLM assistant referencing empirical telemetry and standard 3GPP specs.
