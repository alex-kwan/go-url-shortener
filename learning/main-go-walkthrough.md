# `main.go` — Senior Engineer Walkthrough for a Junior Developer

This document explains `cmd/server/main.go` in plain language, with the kind of practical context you’d get from a senior engineer on your team.

---

## Big Picture: What `main.go` is responsible for

`main.go` is the app **orchestrator**. It should do only a few things:

1. Load configuration.
2. Build dependencies (logger, service, router).
3. Start the HTTP server.
4. Wait for shutdown signals.
5. Gracefully shut down.

It should **not** contain business logic (that belongs in `internal/service`) and should avoid HTTP details (that belongs in `internal/http`).

---

## Current file

```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	internalhttp "go-url-shortener/internal/http"
	"go-url-shortener/internal/config"
	"go-url-shortener/internal/service"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	urlService := service.NewInMemoryURLService()
	handler := internalhttp.NewRouter(urlService)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("starting server", "port", cfg.Port)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("shutting down server")
	_ = server.Shutdown(ctx)
}
```

---

## Section-by-section explanation

## 1) Imports

- `context`, `time`: used to control shutdown timeout.
- `net/http`: the HTTP server itself.
- `log/slog`: structured logs.
- `os`, `os/signal`, `syscall`: OS signal handling (`SIGINT`, `SIGTERM`).
- Internal packages:
  - `internal/config`: env/config loading.
  - `internal/service`: business/service layer.
  - `internal/http`: router and handlers.

**Senior note:** If `main.go` imports too many internal packages, it can become tightly coupled. Keep the dependency graph simple.

---

## 2) Load config and logger

```go
cfg := config.Load()
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
```

- `config.Load()` gives runtime values like port and timeouts.
- `slog` JSON output makes logs easier to search in cloud systems.

**Senior note:** JSON logs are much better than plain text once you deploy. You can query fields like `port` or `error` directly.

---

## 3) Build app dependencies

```go
urlService := service.NewInMemoryURLService()
handler := internalhttp.NewRouter(urlService)
```

- You create the service implementation (currently in-memory).
- You inject that service into the router.

**Senior note:** This is dependency injection (manual style). Great for testing and swapping implementations later (Postgres/Redis-backed service).

---

## 4) Configure `http.Server`

```go
server := &http.Server{
	Addr:         ":" + cfg.Port,
	Handler:      handler,
	ReadTimeout:  cfg.ReadTimeout,
	WriteTimeout: cfg.WriteTimeout,
	IdleTimeout:  60 * time.Second,
}
```

- `Addr`: listening socket.
- `Handler`: your router.
- `ReadTimeout`/`WriteTimeout`: protects against hanging clients.
- `IdleTimeout`: controls keep-alive idle connections.

**Senior note:** Timeouts are part of security and stability, not just performance tuning.

---

## 5) Start server in a goroutine

```go
go func() {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}()
```

- `ListenAndServe()` blocks forever while server runs.
- Running it in `go func()` lets `main()` keep going and wait for signals.
- `http.ErrServerClosed` is expected when shutting down gracefully.

**Senior note:** If you don’t start this in a goroutine, you never reach shutdown signal handling logic below.

---

## 6) Wait for OS shutdown signal

```go
stop := make(chan os.Signal, 1)
signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
<-stop
```

- Creates a signal channel with buffer size `1`.
- Registers two signals:
  - `SIGINT` (Ctrl+C)
  - `SIGTERM` (typical container/platform stop signal)
- `<-stop` blocks until one arrives.

**Senior note:** This is the standard production shutdown trigger path.

---

## 7) Graceful shutdown with timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

logger.Info("shutting down server")
_ = server.Shutdown(ctx)
```

- `WithTimeout` returns two values:
  - `ctx` (context carrying timeout)
  - `cancel` (cleanup function)
- `defer cancel()` ensures timer/resources are released.
- `server.Shutdown(ctx)`:
  1. stops accepting new requests,
  2. waits for in-flight requests to finish,
  3. stops when timeout expires.

**Senior note:** Always use graceful shutdown in APIs; abrupt exits cause bad user experience and inconsistent writes.

---

## Practical gotchas you should watch for

1. Ignoring shutdown errors (`_ = server.Shutdown(ctx)`).
   - For production, prefer logging the error.

2. Exiting from goroutine with `os.Exit(1)`.
   - It’s fine for hard failure, but be intentional because deferred cleanup won’t run after `os.Exit`.

3. In-memory service is not persistent.
   - Restart clears data; this is expected in scaffold mode.

4. Missing readiness checks for real dependencies.
   - Once Postgres/Redis are wired, readiness should verify connectivity.

---

## How I’d explain runtime flow in one sentence

“Boot config and dependencies, start server asynchronously, block on stop signal, then gracefully drain and shutdown within 10 seconds.”

---

## What to improve next (engineering progression)

1. Replace in-memory service with Postgres + Redis-backed implementation.
2. Log shutdown errors explicitly.
3. Add integration test for startup/shutdown behavior.
4. Add context propagation into service/store calls.

---

## Quick self-check questions (for mastery)

1. Why is `ListenAndServe` in a goroutine?
2. Why do we ignore `http.ErrServerClosed`?
3. Why is `defer cancel()` still useful if timeout expires anyway?
4. What happens if you remove `<-stop`?
5. What changes once service becomes DB-backed?

If you can answer all five clearly, you understand this `main.go` at a professional level.
