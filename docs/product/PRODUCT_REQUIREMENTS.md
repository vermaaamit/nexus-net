# NEXUS-NET Product Requirements Document (PRD)
**Version:** 1.0.0  
**Phase:** Release 1.0 (MVP Foundation & Protocol Doctor)

---

## 1. Functional Scope (Release 1.0)
1. **Engine E01 (Network Data Gateway):**
   - Ingest authorized PCAP / PCAPNG packet captures via REST and streaming socket.
   - Extract flow metadata (timestamp, 5-tuple, protocol, packet sizes, inter-arrival times).
2. **Engine E02 (Protocol Intelligence):**
   - TCP: Duplicate ACKs, Out-of-Order delivery, ZeroWindow, Reset causes.
   - UDP / GTP-U: Tunnel endpoint IDs (TEID), dropped encapsulated payloads.
   - DNS: Resolution latency, ServFail, NXDomain, TTL analysis.
3. **Engine E04 (Cross-Layer Correlation):**
   - Time-window sliding correlation between RAN telemetry (SINR/RSRP) and Transport (TCP retransmissions).
4. **Engine E05 (Causal Intelligence - CCCI):**
   - Generate Directed Acyclic Graph (DAG) distinguishing root cause from symptoms with confidence metrics.
5. **Engine E06 (Communication Quality & Verification):**
   - Compute MOS scores and provide automated before/after verification on authorized actions.

---

## 2. User Experience Requirements
- **Executive Header:** Must be clean, crisp, light-themed, featuring site selector, active scenario selector, real-time status pills, global search, and operator profile.
- **Full View Workspace:** Edge-to-edge layout, tabbed navigation across 8 core consoles (Overview, Topology Digital Twin, CCCI Causal Engine, Protocol Doctor, 5G Slicing KPIs, Remediation, Predictive SLA, Audit).
- **Client Demonstration Ready:** Dynamic scenario toggling (TN-001 through TN-004), interactive What-If simulation, and instant 1-click action approval with real-time verification graphs.
