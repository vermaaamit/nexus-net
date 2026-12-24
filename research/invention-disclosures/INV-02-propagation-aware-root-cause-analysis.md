# INVENTION DISCLOSURE: INV-02
## Title: Propagation-Aware Root Cause Analysis Engine for Cross-Domain Telecom Degradation
**Status:** Research Invention Disclosure  
**Core Product Engine:** Engine E05 / CCCI Component 2  
**Lead Inventor:** Amit Verma  
**Date:** 22 November 2026  

---

### 1. Technical Problem
A single infrastructure failure in a 5G core network (such as a UPF packet ring buffer overrun) cascades through transport and application protocols:
1. UPF drops packets on the N3 interface.
2. The user TCP stack observes gaps, generating triplicate duplicate ACKs.
3. The sender TCP engine collapses its congestion window ($cwnd$) from 64 KB to 4 KB.
4. The user application perceives high latency ($+280\,\text{ms}$) and video buffering.

Traditional monitoring systems generate 4 independent alerts across NOC dashboards (UPF alert, Transport alert, TCP alert, QoE alert). Engineers waste critical MTTR manually checking whether the root cause was radio interference, fiber cuts, DNS failures, or core overload.

---

### 2. Proposed Solution: The CCCI Causal DAG
NEXUS-NET implements a **Propagation-Aware Directed Acyclic Graph (DAG)**:
* Nodes represent network layers and components ($L_1 \text{ RF}$, $L_2 \text{ Transport}$, $L_3 \text{ UPF}$, $L_4 \text{ TCP}$, $L_7 \text{ App}$).
* Directed edges represent known physical and protocol dependencies ($L_3 \rightarrow L_4 \rightarrow L_7$).
* The engine performs topological sorting and calculates in-degree root origin:
  $$\text{Root} = \arg\min_{n \in \text{Anomalies}} \text{InDegree}(n)$$
* Computes Bayesian posterior confidence score:
  $$P(\text{Root} \mid \text{Observations}) = 0.942 \pm 0.058$$
* **Systematic Counter-Hypothesis Refutation:** Explicitly checks and refutes alternative failure hypotheses (e.g. RF shadowing is refuted by checking nominal 256-QAM modulation and SINR $\ge 28.5\,\text{dB}$).

---

### 3. Key Differentiators over Prior Art
1. Separates verified empirical observations from analytical inferences.
2. Explicitly exposes confidence and uncertainty margins.
3. Eliminates alarm storms by collapsing cascading symptoms into a single root cause investigation.
