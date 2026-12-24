# NEXUS-NET
### Vendor-Neutral Cross-Layer Autonomous Telecom Intelligence Platform
**Version:** 1.0.0 Enterprise Master Plan  
**Tagline:** *Making Every Communication Intelligent.*

---

## 🚀 Overview
NEXUS-NET is a vendor-neutral cross-layer autonomous telecom intelligence platform engineered for Tier-1 Mobile Network Operators (Jio, Airtel, Vodafone Idea, Private 5G, and enterprise data centers). It connects network symptoms with their underlying causes across protocols and telecom domains using **Cross-Layer Causal Communication Intelligence (CCCI)**.

---

## 📑 Official Product Master Plan v1.0 Implementation

| Part | Title | Scope & Deliverables |
|---|---|---|
| **Part 1** | **Product Definition & Positioning** | Identity matrix, 8 core mission pillars, what we are NOT building vs what we ARE building (`docs/product/PART_1_PRODUCT_DEFINITION.md`). |
| **Part 2** | **Innovation & Differentiation** | Cross-Layer Causal Communication Intelligence (CCCI), 5 proprietary tech components (COMP-01 to COMP-05), 7-axis differentiation matrix, 5 invention disclosures (`INV-01` to `INV-06`). |
| **Part 3** | **Complete Product Modules** | 12 Core Engines (E01–E12) inventory, release roadmap (Release 1.0, 1.5, 2.0), inter-engine communication fabric (`docs/product/PART_3_COMPLETE_PRODUCT_MODULES.md`). |
| **Part 4** | **Protocol Coverage Roadmap** | Seven OSI layers correlated with 3GPP cellular stacks, Phase A (Initial), Phase B (Advanced), and Phase C (Telecom-Specific) (`docs/protocols/PART_4_PROTOCOL_COVERAGE.md`). |
| **Part 5** | **Future Capabilities & Commercial Modules** | 6 packaged commercial products (NEXUS-VOICE, NEXUS-PROTOCOL, NEXUS-MOBILITY, NEXUS-SECURE, NEXUS-TWIN, NEXUS-AUTO), 14 future capabilities across 5G-A and 6G (`docs/product/PART_5_FUTURE_TELECOM_CAPABILITIES.md`). |

---

## 🖥️ Professional Control Center GUI (Client Demo Ready)
The platform features an enterprise, client-facing GUI located at `frontend/nexus-net-control-center/`.

### Launching the Platform:
```bash
# Launch from repository root (auto-detects open port, default 8085/8086):
bash launch.sh

# Or from inside frontend:
cd frontend/nexus-net-control-center && bash launch.sh
```
Open **`http://localhost:8085/index.html`** in your browser.

### Key Console Capabilities:
1. **Proper Light Executive Header:**
   - Real-time backend connection pill (`BACKEND LIVE: CONNECTED`), active site switcher (`APAC-MUMBAI-5G-LAB`, `EU-FRANKFURT-EDGE`, `US-ASHBURN-TRANS`), production network domain filter (`ALL`, `5G_CORE`, `RAN_RADIO`, `TRANSPORT`, `SLICING`), Master Plan navigation modal (Parts 1–5), global search (`⌘K`), time filters, and AI Copilot (E12).
2. **12 Core Engines Real-Time Grid (Part 3):**
   - Active telemetry indicators for all 12 microservice engines (E01–E12) with stack, throughput, and release phase.
3. **Protocol Doctor & Coverage Architecture (Part 4):**
   - OSI L1–L7 layers breakdown, live packet counters across Phase A/B/C protocols, PCAP drag-and-drop file upload, and real-time deep header hex/decapsulation inspector.
4. **CCCI Causal Root Cause Engine (Part 2):**
   - Structural Directed Acyclic Graph (DAG) separating verified facts from hypotheses with 94.2% confidence.
5. **Governed Autonomous Remediation (Part 2 & Part 5):**
   - Controlled risk-bounded action proposals with blast-radius containment, dry-run simulation, 1-click execution, and automatic before-and-after quality verification.

---

## 🏛️ Enterprise Repository Structure
```
nexus-net-platform/
├── .gitlab-ci.yml                           # 7-stage CI/CD pipeline
├── Makefile                                 # Build, test & automation targets
├── docker-compose.yml                       # Multi-service local orchestrator
├── launch.sh                                # Automated production launcher
├── docs/                                    # Enterprise Master Plan & Governance
│   ├── product/
│   │   ├── PART_1_PRODUCT_DEFINITION.md     # Official Part 1 Product Definition
│   │   ├── PART_2_INNOVATION_AND_DIFFERENTIATION.md # Part 2 CCCI & Differentiation
│   │   ├── PART_3_COMPLETE_PRODUCT_MODULES.md       # Part 3 12 Core Engines (E01-E12)
│   │   └── PART_5_FUTURE_TELECOM_CAPABILITIES.md   # Part 5 Commercial Products
│   ├── protocols/
│   │   └── PART_4_PROTOCOL_COVERAGE.md      # Part 4 OSI L1-L7 & Phase A/B/C
│   ├── architecture/
│   │   ├── SYSTEM_ARCHITECTURE.md           # Modular Clean Architecture
│   │   └── SECURITY_ARCHITECTURE.md         # Zero-Trust & cryptographic audit
│   └── engineering/
│       ├── ENGINEERING_STANDARDS.md         # Go, Python, and UI standards
│       └── TESTING_STRATEGY.md              # TN-001 to TN-010 regression suite
├── research/
│   ├── invention-disclosures/               # INV-01 through INV-06 formal filings
│   └── prior-art/                           # Prior art & Indian Patent Act Sec 3(k)
├── frontend/
│   └── nexus-net-control-center/            # Light-theme Enterprise Client GUI
│       ├── index.html                       # Edge-to-edge multi-console layout
│       ├── styles.css                       # Enterprise design system
│       ├── app.js                           # 100% dynamic API client & state manager
│       ├── launch_gui.py                    # Multi-endpoint REST & streaming server
│       └── launch.sh                        # Launcher script
└── backend/
    ├── go-services/                         # Clean Architecture Go microservices
    └── python-services/                     # FastAPI / PyTorch / Ray analytics
```
├── docs/                                    # Enterprise Governance Documents
│   ├── architecture/
│   │   ├── SYSTEM_ARCHITECTURE.md           # 12-engine system architecture
│   │   └── SECURITY_ARCHITECTURE.md         # Zero-Trust & cryptographic audit
│   ├── product/
│   │   ├── PRODUCT_VISION.md                # Vision and CCCI core concepts
│   │   └── PRODUCT_REQUIREMENTS.md          # Release 1.0 PRD
│   ├── engineering/
│   │   ├── ENGINEERING_STANDARDS.md         # Go, Python, and UI standards
│   │   ├── TESTING_STRATEGY.md              # TN-001 to TN-010 regression suite
│   │   └── DEVSECOPS_STRATEGY.md            # SonarQube, Trivy, Karate gates
│   └── api/
│       └── API_STANDARDS.md                 # OpenAPI 3.0 standards
├── frontend/
│   └── nexus-net-control-center/            # Professional Client GUI
│       ├── index.html                       # Light header & full-view layout
│       ├── styles.css                       # Enterprise CSS styling
│       ├── app.js                           # Real-time state & scenario controller
│       └── Dockerfile                       # Production Nginx container
├── backend/
│   ├── go-services/
│   │   └── network-data-gateway/            # Go telemetry ingestion service
│   │       ├── cmd/main.go
│   │       └── Dockerfile
│   └── python-services/
│       └── causal-intelligence/             # Python CCCI Causal Engine (E05)
│           ├── src/nexus_causal/main.py
│           └── Dockerfile
└── shared/
    └── api-contracts/
        └── openapi.yaml                     # OpenAPI 3.0 specifications
```
