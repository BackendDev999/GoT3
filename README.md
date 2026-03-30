# Testing Task 3 — Observability & integration testing

Go service layout (hex-style): **HTTP → handler → use case → repository**, with structured logging, Prometheus metrics, OpenTelemetry tracing helpers, and Testcontainers-based integration tests.

## Layout

| Path | Purpose |
|------|---------|
| `cmd/app` | Application entrypoint (`main`) — wires config, observability, repo, use cases, HTTP |
| `internal/config` | Environment-based settings (e.g. `PORT`) |
| `internal/domain` | Entities and repository interfaces |
| `internal/repo` | Persistence implementations (in-memory for the runnable app) |
| `internal/usecase` | Application / business orchestration |
| `internal/handler` | HTTP transport (`/health`, `/metrics`, `/demo`, `/v1/orders`) |
| `internal/observability` | Logging, metrics, tracing helpers |
| `internal/testing/setup` | Postgres + WireMock testcontainers (used by integration tests) |
| `testing/integration` | Integration tests (Docker required) |
| `.env.example` | Documented environment variables |
| `*.md` | Task answers and notes (`ANSWERS.md`, `LOGGING.md`, …) |

**Request flow:** `POST /v1/orders` → `handler` → `usecase.OrderService.CreateOrder` → `repo.OrderMemory` (demo uses `GET /demo` for the same stack).

## Run the API

### Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP listen port (`8080` or `:8080`) |

```bash
cp .env.example .env
```

The process loads `.env` from the working directory when present. Override with `PORT=3000 go run ./cmd/app`.

### Locally (Go installed)

```bash
go run ./cmd/app
```

### With Docker

```bash
docker build -t order-api .
docker run --rm -p 8080:8080 order-api
```

Port override:

```bash
docker run --rm -e PORT=3000 -p 3000:3000 order-api
```

With env file:

```bash
docker run --rm --env-file .env -p 8080:8080 order-api
```

### Verify

- `GET http://localhost:8080/health` — `ok`
- `GET http://localhost:8080/metrics` — Prometheus metrics
- `GET http://localhost:8080/demo` — creates a demo order via handler → use case → repo (JSON)
- `POST http://localhost:8080/v1/orders` with body `{"customer_id":"c1","amount_cents":1000}` — same stack, `201` + JSON

## Tests

```bash
go test ./... -short
```

```bash
go test ./...
```

Integration tests need Docker; they skip if the daemon is unavailable.

## Requirements

- Go 1.18+
- Docker (container image and integration tests)

## GitHub (optional)

Suggested **topics**: `go`, `opentelemetry`, `prometheus`, `testcontainers`, `integration-testing`, `observability`, `clean-architecture`

## Commits

Prefer small commits (e.g. `refactor: move observability under internal`, `feat: order use case and handler`).
