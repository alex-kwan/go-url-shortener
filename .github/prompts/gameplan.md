# ⭐ Project 3: Go URL Shortener — Full 2–3 Day Game Plan

## Goal
Build and deploy a production-style URL shortener in Go with:
- Fast redirects
- Persistent short links
- Basic abuse protection (rate limiting)
- Observability (logging + metrics)
- Containerized local/dev workflow
- Live deployment on Fly.io

This is intentionally scoped as an MVP you can ship in **2 days**, with **Day 3 optional** for polish and analytics.

---

## What the Product Should Do (MVP)

### Core user flows
1. **Create short URL**
	 - Input: long URL (required), optional custom alias, optional expiry date
	 - Output: short URL + metadata
2. **Visit short URL**
	 - Redirects to original URL (HTTP 302 initially; can switch to 301 later)
3. **Health and service introspection**
	 - `/healthz` for liveness
	 - `/readyz` for DB/Redis readiness
	 - `/metrics` for Prometheus scrape

### MVP constraints
- No authentication required (public service)
- Basic validation only (valid URL, alias format)
- Rate-limit create endpoint to reduce abuse
- Track click count + last access time

### Nice-to-have (Day 3)
- Simple analytics endpoint per short code
- API docs and examples
- Improved test coverage

---

## Recommended Tech Stack

- **Language**: Go 1.22+
- **Router**: `chi` (lightweight and ergonomic)
- **DB**: PostgreSQL (source of truth for links)
- **Cache**: Redis (hot redirects + rate limiting)
- **Migrations**: `goose` or `golang-migrate`
- **Metrics**: Prometheus client (`promhttp`)
- **Logging**: `slog` (structured JSON logs)
- **Config**: env vars (`godotenv` optional for local)
- **Deploy**: Fly.io

---

## Architecture (Simple + Practical)

### Request flow
1. `POST /api/v1/shorten`
	 - Validate URL + alias
	 - Enforce rate limit in Redis
	 - Generate code if alias missing
	 - Save in Postgres
	 - Warm Redis cache
2. `GET /:code`
	 - Lookup in Redis first
	 - Fallback to Postgres on cache miss
	 - Increment click count async/sync (MVP: sync DB update is fine)
	 - Redirect to long URL

### Data ownership
- **Postgres**: canonical link records and analytics counters
- **Redis**: short-lived cache + rate-limit buckets

### Suggested table schema (`urls`)
- `id` UUID PK
- `code` TEXT UNIQUE NOT NULL
- `original_url` TEXT NOT NULL
- `created_at` TIMESTAMP NOT NULL DEFAULT now()
- `expires_at` TIMESTAMP NULL
- `click_count` BIGINT NOT NULL DEFAULT 0
- `last_accessed_at` TIMESTAMP NULL

Indexes:
- unique index on `code`
- optional index on `expires_at`

---

## Suggested Repo Structure

```txt
/cmd/server/main.go
/internal/config/config.go
/internal/http/router.go
/internal/http/handlers/*.go
/internal/service/url_service.go
/internal/store/postgres/*.go
/internal/cache/redis/*.go
/internal/middleware/*.go
/internal/metrics/metrics.go
/migrations/*.sql
/Dockerfile
/docker-compose.yml
/README.md
```

Keep things small: handler → service → store/cache layers.

---

## Day-by-Day Execution Plan

## Day 1 — Build the Core App

### 1) Scaffold and baseline
- Initialize module
- Add deps (`chi`, `pgx`, `go-redis`, `prometheus`, migration tool)
- Add Makefile targets: `run`, `test`, `migrate-up`, `migrate-down`, `lint`

### 2) Database and config
- Create initial SQL migration for `urls`
- Implement config loading from env:
	- `PORT`
	- `DATABASE_URL`
	- `REDIS_ADDR` / `REDIS_PASSWORD`
	- `BASE_URL`
	- `RATE_LIMIT_RPS`

### 3) Routing + handlers
- Add routes:
	- `POST /api/v1/shorten`
	- `GET /:code`
	- `GET /healthz`
	- `GET /readyz`
	- `GET /metrics`
- Implement payload validation and clean error responses

### 4) Postgres + Redis wiring
- Save/lookup URLs in Postgres
- Add Redis cache for `code -> original_url`
- Add TTL policy (e.g., 24h cache, refresh on read)

### Day 1 deliverable
- You can create a short URL and successfully redirect
- App runs locally with Postgres and Redis via compose

---

## Day 2 — Production Readiness + Deploy

### 1) Abuse prevention + reliability
- Add rate limiting middleware for create endpoint
	- Per-IP sliding/fixed window in Redis
- Add request ID middleware
- Add structured logs for each request/response status

### 2) Metrics and observability
- Track counters/histograms:
	- `http_requests_total`
	- `http_request_duration_seconds`
	- `shorten_requests_total`
	- `redirect_requests_total`
	- `cache_hits_total`, `cache_misses_total`

### 3) Containerization
- Write production Dockerfile (multi-stage build)
- Add `docker-compose.yml` for app + postgres + redis
- Verify local boot with one command

### 4) Deploy to Fly.io
- Provision Fly app + secrets
- Attach managed Postgres/Redis (or external services)
- Run migrations on deploy
- Smoke test endpoints in live environment

### Day 2 deliverable
- Public URL shortener deployed and reachable
- Basic metrics + logs available

---

## Day 3 (Optional) — Polish, Quality, Analytics

### 1) Testing
- Unit tests for:
	- code generation / alias conflicts
	- URL validation
	- rate limiter behavior
- Integration test for create + redirect path

### 2) Documentation
- Expand README:
	- architecture overview
	- local setup
	- env vars
	- API examples (`curl`)
	- deployment notes

### 3) Click analytics
- Add endpoint: `GET /api/v1/links/:code/stats`
- Return:
	- click count
	- created at
	- last accessed at
	- optional top referrers (future)

### Day 3 deliverable
- MVP hardening complete, easier handoff, better demo quality

---

## API Contract (MVP)

### `POST /api/v1/shorten`
Request:
```json
{
	"url": "https://example.com/very/long/path",
	"custom_alias": "my-link",
	"expires_at": "2026-03-01T00:00:00Z"
}
```

Response:
```json
{
	"code": "my-link",
	"short_url": "https://sho.rt/my-link",
	"original_url": "https://example.com/very/long/path",
	"expires_at": "2026-03-01T00:00:00Z"
}
```

### `GET /:code`
- 302 redirect to original URL
- 404 if code not found
- 410 if expired

---

## Definition of Done (Ship Checklist)

- [ ] Create + redirect works end-to-end
- [ ] Redis cache integrated for redirect path
- [ ] Postgres persistence and migration in place
- [ ] Rate limiting on shorten endpoint
- [ ] Health/readiness/metrics endpoints available
- [ ] Dockerfile + compose working locally
- [ ] Fly.io deployment live
- [ ] README documents setup + API usage

---

## Common Risks and Fast Mitigations

- **Code collision on short IDs**
	- Mitigation: unique DB constraint + retry generation
- **Open redirect/security issues**
	- Mitigation: strict URL parsing, allow only `http/https`
- **Service abuse/spam**
	- Mitigation: per-IP rate limit + optional blocklist later
- **Cache inconsistency**
	- Mitigation: DB as source of truth, cache-aside pattern
- **Deployment config drift**
	- Mitigation: single env var contract across local/prod

---

## AI-First Execution Tips (to move faster)

- Generate scaffolding and repetitive boilerplate with AI
- Keep prompts task-focused (one subsystem at a time)
- After each generated block: run tests/build immediately
- Ask AI to produce migration SQL + handler tests + README snippets

Go services are compact; with disciplined scope, AI can implement most boilerplate quickly while you focus on architecture and validation.