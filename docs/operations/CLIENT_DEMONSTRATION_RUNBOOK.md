# NEXUS-NET Executive Client Demonstration Runbook
**Target Audience:** CTO, VP of Network Operations, Lead 5G Core/RAN Architects (Jio, Airtel, Vodafone Idea, Private 5G)  
**Demonstration Length:** 25 Minutes  
**Scenario Tested:** TN-001 (5G UPF Buffer Congestion ➔ TCP Retransmission Collapse)

---

## 🎬 1. Executive Setup (Minute 0 - 3)
1. Start the platform: `bash launch.sh` (or `python3 launch_gui.py`).
2. Open the browser: `http://localhost:8085/index.html`.
3. Highlight the **Clean Light Header**:
   - Show the live cluster status (`ONLINE`), active site (`APAC-MUMBAI-5G-LAB`), and the demo scenario selector (`TN-001`).
   - Mention the core tagline: *"Making Every Communication Intelligent."*

---

## 🔍 2. Symptom Detection & Slicing Pulse (Minute 3 - 8)
1. **Executive Overview Tab:**
   - Point out the active critical incident: `INC-2026-9041: 5G eMBB Subscriber Data Degradation`.
   - Show the elevated TCP retransmission rate ($8.42\%$, normal SLA $< 1.5\%$).
   - Show the Layer Health breakdown: Physical L1/L2 is nominal ($99\%$), but Transport L4 ($61\%$) and Network L3 ($58\%$) are critical.
2. **Cross-Layer Topology Tab:**
   - Show the interactive telecom digital twin.
   - Point to the pulsating red link and glowing node: `UPF-EDGE-01` (N3 buffer $98.4\%$).
   - Demonstrate the node inspection drawer displaying real-time eBPF drop counters ($62,410\,\text{pkts/s}$).

---

## 🧠 3. CCCI Causal Root Cause Engine (Minute 8 - 15) [THE HERO MOMENT]
1. Switch to the **CCCI Causal Root Cause Engine** tab:
   - Walk through the Directed Acyclic Graph (DAG):
     * Step 1 (Origin): `UPF-EDGE-01` N3 buffer exhaustion ($6.24\%$ drops).
     * Step 2 (Transport): TCP triplicate duplicate ACKs and cwnd collapse.
     * Step 3 (Symptom): HTTP TTFB latency spike ($+280\,\text{ms}$).
   - **Show the Mathematical Rigor:** Confidence is $94.2\%$ with $\pm 5.8\%$ uncertainty.
   - **Show Discarded Hypotheses:** Explain how the CCCI algorithm systematically refuted RF shadow fading (SINR was nominal at $28.5\,\text{dB}$) and DNS failure with empirical evidence.

---

## 🔬 4. Deep Protocol Doctor Inspection (Minute 15 - 18)
1. Switch to the **Protocol Doctor** tab:
   - Click **"Upload / Ingest PCAP"** to simulate real-time packet parsing.
   - Click on packet `PKT-48219` to show decapsulated GTP-U TEID `0x0000a41f` and the duplicate ACK sequence.

---

## 🛡️ 5. Governed Closed-Loop Remediation & Verification (Minute 18 - 23)
1. Switch to **Governed Remediation & Verification**:
   - Click **"Simulate Remediation"** to run a What-If digital twin simulation (blast radius is restricted to the local cell subnet).
   - Click **"Approve & Execute Action"**:
     * Watch the status turn to `EXECUTED & VERIFIED ✓`.
     * Watch the **Before vs. After (INV-06)** panel show verified metrics: TCP retransmissions plunge from $8.42\%$ to $0.78\%$, and latency drops from $298\,\text{ms}$ to $16.4\,\text{ms}$.
     * Show the newly generated tamper-evident SHA-256 cryptographic audit record.

---

## 🤖 6. AI Telecom Assistant & Q&A (Minute 23 - 25)
1. Open the AI Assistant and click: *"Why is TCP retransmission high on gNodeB-104?"*
2. Show that the assistant references verifiable empirical observations and 3GPP Rel-17 specifications rather than inventing text.
