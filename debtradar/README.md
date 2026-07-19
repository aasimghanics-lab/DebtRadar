# DebtRadar

A technical-debt tracking and modernization dashboard: teams log debt items
(deprecated middleware, blocking DB calls, duplicated logic, unpinned
dependencies), triage them by severity, and track resolution over time.

Built to mirror the day-to-day of Applied Systems' Epic Engineering team —
identifying and reducing technical debt, shipping tested changes through
CI/CD, and running on cloud infrastructure defined as code.

## Why this stack

Every piece here was chosen to match a specific line in the job posting,
not picked arbitrarily:

| Posting asks for | This project has |
|---|---|
| Go | REST API, stdlib `net/http`, no framework dependencies |
| C# (preferred) | `alertservice/` — a .NET 8 worker that polls the Go API and raises SLA-breach alerts; models a legacy-.NET-meets-new-Go-service integration pattern common mid-modernization |
| React (preferred) | Lightweight dashboard (kept framework-free here to stay dependency-light; React used in other projects — see AgentFlight, RepoLens) |
| SQL / REST APIs | REST API with filtering; store interface designed as a drop-in swap for a Postgres-backed repository |
| gRPC (preferred) | `.proto` service definition documenting the same domain as a gRPC contract (see note below) |
| CI/CD | GitHub Actions: Go vet → test w/ race detector → coverage gate → build; C# build → test; then Docker image builds for all three services |
| Testing / code quality | Go: 7 unit tests, race-detector clean, `go vet` clean. C#: 6 unit tests via a dependency-free test runner (no NuGet required) |
| Cloud infrastructure (GCP, Kubernetes, Terraform) | Terraform config provisioning Cloud Run services; Dockerfiles with liveness/readiness probes wired for Kubernetes-style health checks |
| Technical debt / modernization focus | The product's actual subject matter |
| Agile / Jira-style workflow | Status field models open → in_progress → resolved, matching a Kanban flow |

**On gRPC:** the REST API is what's implemented and tested. The `.proto`
file in `backend/proto/` documents how the same service would be exposed
over gRPC for internal service-to-service calls — this is included as a
design artifact, not a compiled/running service, since generating and
wiring gRPC stubs was out of scope for a focused demo.

**On Docker/Terraform:** the Go application is built and tested in this
environment (`go vet`, `go test`, `go build` all pass — see `backend/`).
The Dockerfiles and Terraform config follow standard, well-established
patterns but were hand-written rather than validated against a live Docker
daemon or GCP project in this sandbox — worth a sanity-check build before
treating them as production-ready.

## Architecture

```
debtradar/
├── backend/              Go REST API (stdlib only)
│   ├── main.go           Entrypoint, graceful shutdown
│   ├── handlers.go       HTTP routing, middleware
│   ├── store.go          In-memory repository (swap-in point for Postgres)
│   ├── handlers_test.go  Unit tests
│   ├── proto/            gRPC service definition (design doc)
│   └── Dockerfile        Multi-stage build, non-root runtime user
├── alertservice/         C# (.NET 8) worker — polls the API, raises SLA alerts
│   ├── Program.cs        Entrypoint (also runs tests via --test flag)
│   ├── DebtRadarClient.cs  Typed HTTP client over the Go API
│   ├── AlertEvaluator.cs   Pure alerting logic, unit-testable in isolation
│   ├── Tests/              Dependency-free test runner (no NuGet needed)
│   └── Dockerfile
├── frontend/
│   ├── index.html        Dashboard (vanilla JS, Chart.js via CDN)
│   └── Dockerfile         nginx static serve
├── terraform/
│   ├── main.tf            Cloud Run services (backend + frontend)
│   └── variables.tf
├── .github/workflows/
│   └── ci.yml              vet → test → coverage gate → build → docker build
└── docker-compose.yml       Local dev: both services + health checks
```

## Running locally

```bash
# Backend
cd backend
go run .
# → listening on :8080

# Frontend (separate terminal)
cd frontend
python3 -m http.server 8081
# → open http://localhost:8081

# Alert service (separate terminal, after the backend is running)
cd alertservice
dotnet run
# → polls the backend once and prints any SLA alerts, then exits
```

Or via Docker Compose (requires Docker):

```bash
docker compose up --build
```

## API

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Liveness/readiness probe |
| GET | `/api/debt-items?severity=&status=` | List, optionally filtered |
| POST | `/api/debt-items` | Create a new debt item |
| GET | `/api/debt-items/{id}` | Get one item |
| PATCH | `/api/debt-items/{id}` | Update status, severity, or estimate |
| DELETE | `/api/debt-items/{id}` | Remove an item |
| GET | `/api/metrics` | Aggregate counts and open-hours estimate |

## Tests

```bash
# Go backend
cd backend
go vet ./...
go test ./... -race -cover

# C# alert service (no NuGet packages required — see NuGet.Config)
cd alertservice
dotnet run -- --test
```

Go: 7 tests, all passing — health check, listing, severity filtering,
creation validation, full create→update→resolve lifecycle, deletion
(including the 404-on-repeat-delete case), and metrics aggregation.

C#: 6 tests, all passing — SLA-age threshold, critical-count threshold,
resolved items correctly excluded, average-remediation-size warning, and
the "no alerts when nothing's wrong" baseline case. Verified end-to-end
against a live instance of the Go backend, not just against test data.
