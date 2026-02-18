# Go URL Shortener Boilerplate Study Guide

This guide explains what was scaffolded, why each piece exists, and how to confidently run, test, build, and deploy from Codespaces.

---

## 1) What Was Just Built

You now have a working Go service scaffold with:
- HTTP server entrypoint
- API routes (`/healthz`, `/readyz`, `/metrics`, `POST /api/v1/shorten`, `GET /{code}`)
- URL creation + redirect business logic (currently in-memory)
- Dockerfile and Docker Compose stack
- SQL migration starter for Postgres schema
- Makefile commands for everyday dev workflow
- Fly.io deployment config

Important: storage is **in-memory today** for app logic, while Postgres/Redis are scaffolded and ready to be wired into runtime logic next.

---

## 2) Project Map (Why Each File Exists)

## Runtime
- `cmd/server/main.go`
  - Application entrypoint.
  - Loads config, creates service/router, starts HTTP server, handles graceful shutdown.

- `internal/config/config.go`
  - Reads environment variables (`PORT`, `BASE_URL`, timeouts).
  - Central place for config defaults.

- `internal/http/router.go`
  - Registers routes and middleware.
  - Handles request parsing, validation errors, status codes, JSON responses, and redirects.

- `internal/service/url_service.go`
  - Business logic for creating and resolving short links.
  - URL validation, alias validation, random code generation, click counting.
  - Uses thread-safe in-memory map (`sync.RWMutex`) for now.

## Testing
- `internal/http/router_test.go`
  - Verifies health endpoint works.
  - Verifies shorten -> redirect flow end-to-end at HTTP layer.

## Infrastructure / Ops
- `Dockerfile`
  - Multi-stage build for a small runtime image.

- `docker-compose.yml`
  - Brings up app + Postgres + Redis together for local/dev stack.

- `migrations/00001_create_urls_table.sql`
  - Initial DB schema migration for `urls` table.

- `fly.toml`
  - Fly.io app deployment config + health check.

- `Makefile`
  - One-command operations for tidy/run/test/build/compose/migrations/deploy.

- `.env.example`
  - Example env values for local development.

---

## 3) Environment Checks (Go + Docker)

Run these first in Codespaces:

```bash
which go
go version
go env GOMOD GOPATH
```

```bash
which docker
docker --version
docker compose version
```

Optional deploy check:

```bash
command -v flyctl && flyctl version || echo "flyctl not installed"
```

If `flyctl` is missing:

```bash
curl -L https://fly.io/install.sh | sh
```

---

## 4) Mastery Workflow: Daily Command Sequence

Use this exact sequence until it becomes muscle memory.

### A) Sync dependencies
```bash
make tidy
```

### B) Fast feedback loop (code-only)
```bash
make test
make build
make run
```

### C) Full stack loop (containers)
```bash
make up
make logs
make down
```

### D) Database migrations (when DB logic is wired)
```bash
DATABASE_URL='postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable' make migrate-up
DATABASE_URL='postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable' make migrate-down
```

### E) Build deployable image
```bash
make docker-build
```

### F) Deploy to Fly.io
```bash
fly auth login
make deploy
```

---

## 5) How to Verify the App Manually

Start app (`make run`) then test:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl http://localhost:8080/metrics | head
```

Create short URL:

```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/long/path"}'
```

Use the returned `short_url` in browser or curl with redirect output:

```bash
curl -i http://localhost:8080/<code>
```

Expected behavior:
- `POST /api/v1/shorten` -> `201 Created`
- `GET /<code>` -> `302 Found` + `Location` header

---

## 6) Build/Test/Run Concepts You Should Master

## Go concepts
- `go mod tidy`: dependency graph cleanup and lock-in
- `go test ./...`: recursive package test run
- `go build`: compile-time correctness and binary creation
- `go run`: quick execution without manual binary management

## API concepts
- Router + middleware chain
- Request decode / response encode
- Status code discipline (`400`, `404`, `409`, `410`, `500`)
- Separation: handler vs service logic

## Infra concepts
- Multi-stage Docker builds
- Compose service orchestration + networking
- Migration lifecycle (`up` / `down`)
- Health checks in deployment config

---

## 7) Current Limits (So You Know What’s Next)

Right now:
- Short-link data is in-memory (resets on restart)
- Postgres/Redis are started via Compose but not yet used by runtime service logic

Next milestone to graduate this scaffold:
1. Replace in-memory service with Postgres-backed store
2. Add Redis cache-aside lookup for redirect path
3. Add readiness checks that verify DB/Redis connectivity
4. Add integration tests against containerized dependencies

---

## 8) 60-Minute Practice Plan (Hands-On)

1. Run `make test`, `make build`, `make run`.
2. Hit all endpoints with `curl`.
3. Run `make up` and inspect `make logs`.
4. Change one handler response and re-run tests/build.
5. Add one new unit test case (invalid URL payload).
6. Revert your test breakage and pass all checks again.

Repeat this cycle until command flow and architecture feel automatic.

---

## 9) Quick Command Cheat Sheet

```bash
# env checks
which go && go version
which docker && docker --version && docker compose version

# dev
make tidy
make test
make build
make run

# full stack
make up
make logs
make down

# image
make docker-build

# deploy
fly auth login
make deploy
```

You now have a solid base to understand Go project setup from zero to deployable scaffold.

---

## 10) Easy Notes from a Senior Engineer

If I were mentoring you on this project, I’d say this first:

### Start with the fastest feedback loop
Don’t begin with deployment. Begin with quick local validation:
1. `make test`
2. `make build`
3. `make run`
4. `curl` the endpoint you changed

If you do this every time, you catch problems early and learn faster.

### Keep file responsibilities clear
- `cmd/server/main.go` = app startup/shutdown and wiring.
- `internal/http/router.go` = HTTP concerns (request parsing, response codes).
- `internal/service/url_service.go` = business rules (validation, alias, link logic).

This separation is what makes large codebases maintainable.

### Graceful shutdown is not optional
The signal-handling code exists so when the app is stopped (`Ctrl+C`, container stop), it:
1. stops accepting new requests,
2. lets in-flight requests finish,
3. exits cleanly.

That protects users from random failed requests during shutdown.

### Why the Dockerfile is split into stages
- Stage 1 builds the Go binary.
- Stage 2 runs only the binary in a minimal image.

This gives you smaller images, better security, and faster deploys.

### What is fully working vs scaffolded
Working now:
- API endpoints
- tests/build
- container build/run

Still scaffolded:
- runtime persistence in Postgres
- runtime cache logic in Redis

So this is a strong foundation, but not final production behavior yet.

---

## 11) Common Beginner Mistakes (and Fixes)

1. **Skipping `make test` before running**
  - Fix: always run `make test` first.

2. **Running `make down` and losing expected data**
  - Note: your current `make down` uses `docker compose down -v`, which removes volumes.

3. **Putting business logic in handlers**
  - Fix: keep handlers thin, move rules to service layer.

4. **Ignoring context/signal shutdown code**
  - Fix: keep graceful shutdown path working as app grows.

5. **Not verifying status codes carefully**
  - Fix: check both body and status (`400/404/409/410/500`) when testing endpoints.

---

## 12) Debugging Workflow (Use This Order)

When something breaks, do this in order:

1. Confirm toolchain:
  - `go version`
  - `docker --version`
  - `docker compose version`

2. Confirm app starts:
  - `make run`

3. Confirm health endpoints:
  - `curl -i http://localhost:8080/healthz`
  - `curl -i http://localhost:8080/readyz`

4. Confirm API behavior:
  - `POST /api/v1/shorten`
  - `GET /{code}` and inspect `Location` header

5. Run tests:
  - `make test`

6. If using containers:
  - `make up`
  - `make logs`
  - `docker compose ps`

This removes guesswork and makes debugging repeatable.

---

## 13) Senior Engineer Daily Command Pack

Use this exact loop during development:

```bash
# 1) basic quality gate
make tidy && make test && make build

# 2) run app
make run

# 3) smoke test in another terminal
curl -i http://localhost:8080/healthz
curl -i -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'

# 4) full stack mode
make up
make logs
make down
```

Optional from Codespaces host browser:

```bash
"$BROWSER" http://localhost:8080/healthz
```

---

## 14) Your Next Learning Milestones

To level up from scaffold to production-ready:
1. Replace in-memory store with Postgres-backed repository.
2. Add Redis cache-aside reads for redirect path.
3. Add readiness checks that actually verify DB and Redis connectivity.
4. Add integration tests with containerized dependencies.
5. Add rate limiting + request logging + basic metrics dashboard usage.

If you implement these with tests and clean layer boundaries, you’ll build real backend engineering confidence quickly.