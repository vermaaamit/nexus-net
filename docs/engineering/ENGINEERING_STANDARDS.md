# NEXUS-NET Engineering Standards
**Version:** 1.0.0

---

## 1. Golang Services
- Clean Architecture (Hexagonal Architecture) structure: `cmd/`, `internal/domain/`, `internal/application/`, `internal/infrastructure/`, `internal/interfaces/`.
- Domain logic must remain independent of external frameworks, databases, and message brokers.
- Mandatory context cancellation (`context.Context`), timeout handling, and structured JSON logging (`zap` or `slog`).
- Unit test coverage target: ≥ 80%.

---

## 2. Python Services (FastAPI & AI / Causal)
- Strict type hints (`pydantic` models, `mypy` enforcement).
- Clean separation between mathematical algorithms (`algorithms/`, `models/`) and REST controllers (`interfaces/`).
- Code linting and formatting enforced with Ruff.
- Production algorithms must reside in version-controlled modules, never in experimental notebooks.

---

## 3. Frontend Standards
- Angular & Modern TypeScript with component-driven architecture.
- Clean separation of UI layout, business services, and real-time state management.
- Responsive, high-density professional presentation with WCAG 2.1 AA accessibility.
