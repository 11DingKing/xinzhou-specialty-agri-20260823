# Xinzhou Specialty Agriculture Cooperative Operations

Go backend for the event-time cooperative that stores, charges, services, and isolates produce lot farmers. Every lot and coldpack has a unique code. Operators allocate compatible silos and coldpacks, technicians run inspection and supplies flows, and the system records alerts, request-correlated audits, and durable outbox work.

## Requirements

- Go 1.23 with `CGO_ENABLED=1`
- SQLite 3 through `github.com/mattn/go-sqlite3`
- Docker for the container workflow

The service is self-contained and does not call online dependencies. Copy `.env.example` to `.env` when using a shell that loads env files, or export the variables directly.

```sh
GOTOOLCHAIN=local go run ./cmd/server
```

The default listener is `:8080`. `/healthz` reports process liveness and `/readyz` verifies the database dependency. The root `Dockerfile` builds `cmd/server`, runs as UID 10001, persists SQLite data under `/data`, and uses `/readyz` for its health check.

```sh
docker build -t xinzhou-specialty-agri-20260823:local .
docker run --rm -p 8080:8080 -v cooperative-data:/data xinzhou-specialty-agri-20260823:local
```

## Authentication And Roles

`POST /api/v1/auth/login` returns an opaque server-side session token. Tokens expire, can be revoked through `POST /api/v1/auth/logout`, and are sent as `Authorization: Bearer <token>`. The demo seed creates:

| Role | Login | Password | Responsibility |
| --- | --- | --- | --- |
| `operator` | `operator@example.com` | `operator-pass` | Lot registration, lifecycle, silo and coldpack allocation |
| `technician` | `technician@example.com` | `technician-pass` | Inspection transitions and supplies consumption |

These credentials are local demonstration defaults and must be replaced for a real deployment.

## Public API

| Method and path | Role | Behavior |
| --- | --- | --- |
| `GET /healthz`, `GET /readyz` | Public | Liveness and dependency readiness |
| `POST /api/v1/auth/login` | Public | Create expiring session |
| `POST /api/v1/auth/logout` | Authenticated | Revoke current session |
| `GET`, `POST /api/v1/lots` | Authenticated | List or register coded lot farmers |
| `POST /api/v1/lots/{id}/status` | Authenticated | Guarded lot lifecycle transition |
| `GET`, `POST /api/v1/reservations` | Authenticated | Query or reserve a named silo/resource window |
| `POST /api/v1/allocations/auto` | Operator | Atomically choose and reserve a compatible silo and, for charging, a healthy coldpack |
| `GET`, `POST /api/v1/inspection` | Authenticated / technician | Query or open inspection work |
| `POST /api/v1/inspection/{id}/status` | Technician | Guarded inspection transition |
| `POST /api/v1/stock/consume` | Technician | Transactional supplies consumption with safety-stock alerting |
| `GET /api/v1/alerts` | Authenticated | Query operational alerts |

Errors use stable codes and include the same request ID returned in `X-Request-ID`.

## Persistence And Recovery

Versioned SQL files under `internal/db/migrations` are embedded into the binary. Migrations run transactionally and are idempotent on restart. The schema has twelve related business tables plus `schema_migrations`, with foreign keys, unique lot/coldpack/silo codes, time-window indexes, state fields, and optimistic versions.

Reservations conditionally claim silos and healthy coldpacks, then write the reservation, audit event, and outbox event in one transaction. Any intermediate error rolls the entire flow back. Stock consumption and inspection flows use the same transaction boundary. SQLite foreign keys and busy timeouts are enabled, and file-backed restart tests prove persisted state survives close/reopen.

Outbox workers atomically lease durable jobs. Another worker cannot claim an unexpired lease; an expired lease can be recovered after a process loss. Successful handlers mark the owned job complete, retryable failures clear the lease with bounded exponential backoff, and exhausted jobs enter a persisted terminal state. Shutdown cancellation propagates through the HTTP server, services, repositories, and worker.

## Verification

```sh
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go build ./...
```

Tests cover authentication and revocation, role authorization, request IDs, state transitions, idempotent allocation, transaction rollback, conditional concurrency, migration upgrades, database restart, pagination and filtering, worker leasing/retry/cancellation, alerting, and HTTP workflows.
