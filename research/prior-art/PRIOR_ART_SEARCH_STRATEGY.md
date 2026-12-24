# Prior-Art Search & Patentability Assessment Strategy
**Scope:** Cross-Layer Causal Communication Intelligence (CCCI) & Inventions INV-01 through INV-06  
**Standards Review:** 3GPP Rel-15/16/17/18 NWDAF, O-RAN Non-RT RIC rApp, ETSI ENI, IETF RFCs  
**Jurisdictions:** India (IPO), United States (USPTO), European Patent Office (EPO), WIPO PCT  

---

## 1. Indian Patent Office (IPO) Guidelines & Section 3(k)
Under the Indian Patents Act, 1970, Section 3(k) states that *“a mathematical or business method or a computer programme per se or algorithms”* are not patentable subject matter.

### How NEXUS-NET Satisfies Technical Effect Requirements:
To overcome Section 3(k) objections, patent claims must demonstrate a **concrete technical effect on a physical telecommunication network**:
1. **Physical Entity Interaction:** The method directly interacts with physical and virtual 5G network functions (gNodeB radio frames, UPF N3 physical interface ring descriptors, Cisco ASR hardware buffers).
2. **Technical Problem Solved:** Resolves physical packet queue congestion, radio-transport mismatch, and TCP window collapse in cellular communication links.
3. **Measurable Hardware/Network Result:** Produces verifiable reduction in transmission delay ($298\,\text{ms} \rightarrow 16.4\,\text{ms}$) and packet loss ($6.24\% \rightarrow 0.01\%$), verifiable via hardware counters.

---

## 2. Key Search Databases & Classification Codes
* **Databases:**
  * Google Patents
  * WIPO PATENTSCOPE
  * Indian Patent Advanced Search System (InPASS)
  * Espacenet (EPO)
* **CPC / IPC Patent Classification Codes:**
  * **H04L 43/08**: Monitoring or testing network traffic parameters (loss, delay, jitter).
  * **H04L 41/06**: Fault management, diagnosis, and correlation of alarms.
  * **H04W 24/02**: Self-organizing networks (SON) and cellular performance management.
  * **H04L 47/10**: Flow and congestion control in communication networks.
