# PART 4 — TELECOM AND NETWORK PROTOCOL COVERAGE

## 1. Seven OSI Layers and 3GPP Cellular Mapping

NEXUS-NET bridges the fundamental divide between traditional IP enterprise networking and 3GPP cellular telecommunications. Rather than viewing telecom interfaces as isolated black boxes, NEXUS-NET implements an engineering correlation model mapping cellular protocols directly alongside the classic OSI / TCP-IP reference model.

```
+-----------------------------------------------------------------------------------------+
| OSI Layer       | Telecom & IP Technologies           | Real-time Inspection Capabilities|
+-----------------+-------------------------------------+----------------------------------+
| L7 Application  | HTTP, HTTPS, DNS, RTP, RTCP         | Voice MOS, DNS RTT, HTTP Latency |
| L6 Presentation | TLS 1.2/1.3, ASN.1 PER/XER          | Handshake delay, cipher analysis |
| L5 Session      | SIP, Diameter, PFCP Session         | Session setup RTT, bearer drops  |
| L4 Transport    | TCP, UDP, QUIC, SCTP                | Retransmissions, window collapse |
| L3 Network      | IPv4, IPv6, GTP-U, NGAP, NAS        | Tunnel TEID tracking, QoS 5QI    |
| L2 Data Link    | Ethernet, MAC, RLC, PDCP            | HARQ retries, PDCP discard rate  |
| L1 Physical     | RF, OFDM, Massive MIMO, Beamforming | RSRP, RSRQ, SINR, interference   |
+-----------------------------------------------------------------------------------------+
```

> [!NOTE]
> The OSI-to-telecom mapping is an engineering correlation model for cross-layer causal attribution, acknowledging that cellular stacks (e.g. 3GPP CUPS, PFCP, GTP-U) span both transport encapsulation and control plane signaling.

---

## 2. Protocol Coverage Roadmap

Protocol support is engineered across three progressive rollout phases, from foundational transport protocols to mission-critical 3GPP 5G Service-Based Architecture (SBA) and RAN protocols:

### Phase A — Initial Foundation Protocols (Production)
* **Transport & Network:** TCP (RFC 793 / RFC 7323), UDP (RFC 768), IPv4 (RFC 791), IPv6 (RFC 8200), ICMP (RFC 792 / RFC 4443).
* **Application & Security:** DNS (RFC 1035), HTTP 1.1 (RFC 2616), HTTPS, TLS 1.2/1.3 (RFC 8446).
* **Capabilities:**
  - Real-time TCP sliding window tracking, zero-window probes, duplicate ACKs, and out-of-order packet reassembly.
  - DNS resolution response time (RTT), server failure (SERVFAIL), and query timeouts.
  - TLS handshake negotiation latency, cipher suite validation, and certificate validity verification.

### Phase B — Advanced Communication Protocols (Production / Release 1.0)
* **Next-Gen Web & Streaming:** QUIC (RFC 9000), HTTP/2 (RFC 7540), HTTP/3 (RFC 9114), WebSocket (RFC 6455).
* **Real-time Voice & Multimedia:** SIP (RFC 3261), RTP (RFC 3550), RTCP (RFC 3556), SRTP (RFC 3711).
* **Capabilities:**
  - SIP session setup latency, INVITE-to-200 OK RTT, bye cause codes (e.g. 486 Busy, 487 Request Terminated).
  - RTP packet loss, inter-arrival jitter, packet transit delay, and dynamic ITU-T G.107 MOS calculation.
  - QUIC stream multiplexing loss vs. connection migration tracking.

### Phase C — 3GPP Telecom-Specific Protocols (Production / Release 1.0 & 1.5)
* **5G SA Core & 4G EPC:**
  - **GTP-U (3GPP TS 29.281):** Tunnel Endpoint Identifier (TEID) mapping, user-plane encapsulation latency, bearer QoS drop correlation.
  - **GTP-C (3GPP TS 29.274):** Core control tunnel creation, modification, and teardown monitoring.
  - **PFCP (3GPP TS 29.244):** Control and User Plane Separation (CUPS) session establishment and modification between SMF and UPF.
  - **NGAP (3GPP TS 38.413):** 5G N2 interface signaling between gNodeB and AMF (PDU session setup, handovers).
  - **NAS (3GPP TS 24.501 / 24.301):** Non-Access Stratum 5G registration, authentication, security mode, and PDU session establishment.
  - **SCTP (RFC 4960):** Stream Control Transmission Protocol association monitoring for telecom signaling transport.
* **O-RAN & Radio Signaling:**
  - **RRC (3GPP TS 38.331):** Radio Resource Control connection establishment, reconfiguration, and failure analysis.
  - **F1AP (3GPP TS 38.473):** O-RAN CU-DU split interface control.
  - **E1AP (3GPP TS 38.463):** O-RAN CU-CP and CU-UP split interface control.
  - **XnAP (3GPP TS 38.423) / S1AP (3GPP TS 36.413):** Inter-gNB mobility signaling and 4G MME handovers.

---

## 3. Passive Telemetry vs. Cryptographic Boundary Handling

NEXUS-NET enforces strict enterprise privacy and carrier data protection standards:
1. **Unencrypted Signaling & Metadata:** Complete deep packet parsing of L2–L4 headers, GTP-U encapsulations, PFCP parameters, DNS queries, and SIP headers.
2. **Encrypted Payloads (TLS 1.3 / SRTP / 5G NAS Ciphering):** Ingestion relies on passive behavioral metadata (packet sizes, inter-packet arrival times, burst durations, TCP/QUIC connection parameters) without breaking cryptographic trust boundaries.
3. **Core NF Telemetry:** Complements packet traces with 3GPP Service-Based Interface (SBI) REST/HTTP2 JSON telemetry ingested directly from AMF, SMF, UPF, and NWDAF.
