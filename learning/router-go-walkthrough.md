# `internal/http/router.go` Walkthrough (Node/Express Friendly)

This guide explains how `router.go` works, why each part exists, and how to read this style of Go HTTP code if you come from Node.

---

## 1) What this file is responsible for

`router.go` is the HTTP transport layer. It handles:

- route registration
- middleware setup
- request JSON parsing
- response JSON formatting
- HTTP status codes
- redirect behavior

It does **not** contain persistence details (that belongs in service/store layers).

---

## 2) Quick mental model (Node -> Go)

If you know Express:

- `chi.NewRouter()` ≈ `express()` router
- `router.Use(...)` ≈ `app.use(...)`
- `router.Get/Post(...)` ≈ `app.get/post(...)`
- handler methods `(w, req)` ≈ `(req, res)`
- `writeJSON(...)` ≈ `res.status(...).json(...)`

Big difference: Go is explicit with types and interfaces.

---

## 3) Imports and dependencies

- `encoding/json`: decode request body / encode response body
- `errors`: compare wrapped errors safely (`errors.Is`)
- `net/http`: standard HTTP primitives
- `strings`, `time`: small utilities
- `chi` and `chi/middleware`: routing + middleware stack
- `promhttp`: Prometheus `/metrics` endpoint
- `internal/service`: business logic interface and domain errors

---

## 4) Data structures in this file

### `type Router struct`
```go
type Router struct {
	service service.URLService
}
```

This stores a service dependency. It is dependency injection by constructor (`NewRouter`).

### request/response DTOs
```go
type shortenRequest struct { ... }
type shortenResponse struct { ... }
```

These are JSON payload shapes for API boundaries.

Node equivalent would just be plain JS objects, but in Go we define explicit structs.

---

## 5) Router setup (`NewRouter`)

```go
func NewRouter(urlService service.URLService) http.Handler {
	r := &Router{service: urlService}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))

	router.Get("/healthz", r.healthz)
	router.Get("/readyz", r.readyz)
	router.Handle("/metrics", promhttp.Handler())
	router.Post("/api/v1/shorten", r.shorten)
	router.Get("/{code}", r.redirect)

	return router
}
```

### Middleware meaning

- `RequestID`: adds a unique request ID (useful for tracing logs)
- `RealIP`: tries to capture the real client IP behind proxies
- `Recoverer`: prevents panic from crashing the process
- `Timeout(30s)`: per-request deadline

### Route map

- `GET /healthz` -> liveness probe
- `GET /readyz` -> readiness probe (currently simple)
- `GET /metrics` -> Prometheus metrics
- `POST /api/v1/shorten` -> create short URL
- `GET /{code}` -> redirect lookup

---

## 6) Health handlers

```go
func (r *Router) healthz(...) { ... }
func (r *Router) readyz(...) { ... }
```

Both return JSON status now. Later, `readyz` should check DB/Redis connectivity.

---

## 7) `shorten` handler flow

`shorten` does this in order:

1. Decode JSON body into `shortenRequest`
2. Parse optional `expires_at` (RFC3339)
3. Call service `Create(...)`
4. Map service errors to HTTP status codes
5. Build response payload with computed short URL
6. Return `201 Created`

### Error mapping in this handler

- invalid body / invalid fields -> `400 Bad Request`
- alias conflict -> `409 Conflict`
- unexpected service error -> `500 Internal Server Error`

This mapping is exactly what good API layers should do.

---

## 8) `redirect` handler flow

`redirect` does this in order:

1. Read path param `code`
2. Call service `Resolve(code)`
3. Map errors to status:
   - not found -> `404`
   - expired -> `410 Gone`
   - unknown error -> `500`
4. On success, `http.Redirect(..., 302)`

302 means temporary redirect; 301 could be considered later depending on product behavior.

---

## 9) Helper functions

### `writeJSON`

```go
func writeJSON(w http.ResponseWriter, status int, payload any)
```

- sets JSON content type
- sets status code
- encodes payload

This avoids repeated response boilerplate in each handler.

### `parseOptionalTime`

- trims whitespace
- if empty: returns `nil` (field optional)
- else parses RFC3339 timestamp

### `getBaseURL`

Chooses URL origin based on request context:

1. if TLS exists -> `https://host`
2. else if `X-Forwarded-Proto` set -> that proto
3. else -> `http://host`

This helps construct `short_url` properly behind proxies/load balancers.

---

## 10) Senior engineer notes

1. Handlers should stay thin; keep business rules in service layer.
2. Error-to-status mapping should be stable and intentional.
3. `readyz` should evolve to real dependency checks before production.
4. `writeJSON` currently ignores encoding errors; consider logging failures.
5. Eventually, split handlers into files by domain as code grows.

---

## 11) Common beginner confusion points

### Why methods like `func (r *Router) shorten(...)`?
That receiver means `shorten` is a method on `Router` and can use `r.service`.

### Why `errors.Is` instead of `err ==`?
Because errors can be wrapped; `errors.Is` is safer and idiomatic.

### Why pointer `*string` for `ExpiresAt` in response?
So `nil` means “not set” and `omitempty` can omit it from JSON.

---

## 12) Hands-on exercises

1. Add validation: reject payload if `url` is empty before service call.
2. Add a test for bad JSON body returning `400`.
3. Add a test for expired link returning `410`.
4. Add request logging middleware and verify request IDs appear.

If you can do these without breaking existing tests, you understand this file well.

---

## 13) Quick API smoke test

```bash
# health
curl -i http://localhost:8080/healthz

# shorten
curl -i -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/some/path"}'

# redirect
curl -i http://localhost:8080/<code>
```

Use this sequence whenever you touch router behavior.
