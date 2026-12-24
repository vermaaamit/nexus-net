# NEXUS-NET API Standards
**Standard:** OpenAPI 3.0.3 Contract-First Design

---

## 1. General Principles
- Resource-oriented URLs: `/api/v1/{domain}/{resource}`.
- Consistent standard error envelope:
```json
{
  "error_code": "ERR_UPF_INGEST_TIMEOUT",
  "message": "N3 interface timeout exceeded 5000ms",
  "timestamp": "2026-11-21T17:48:12Z",
  "details": []
}
```
- RFC-3339 UTC timestamps across all telemetry and event contracts.
- Mandatory idempotency keys for remediation execution POST requests.
- Backward compatibility: Semantic versioning of all endpoints.
