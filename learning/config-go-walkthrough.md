# `internal/config/config.go` Walkthrough (Node Dev Friendly)

This file is responsible for loading runtime config from environment variables with safe defaults.

---

## 1) What this file does

It builds a `Config` struct with:

- `Port` (default: `8080`)
- `BaseURL` (default: `http://localhost:<port>`)
- `ReadTimeout` (default: `10s`)
- `WriteTimeout` (default: `10s`)

So the app can run even if no env values are provided.

---

## 2) Struct definition

```go
type Config struct {
	Port         string
	BaseURL      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}
```

Think of this like a typed config object in Node:

```js
const config = {
  port: "8080",
  baseURL: "http://localhost:8080",
  readTimeout: 10000,
  writeTimeout: 10000,
}
```

Difference: Go enforces types at compile time.

---

## 3) `Load()` function

```go
func Load() Config {
	port := getEnv("PORT", "8080")
	baseURL := getEnv("BASE_URL", "http://localhost:"+port)

	return Config{
		Port:         port,
		BaseURL:      baseURL,
		ReadTimeout:  getEnvDurationSeconds("READ_TIMEOUT_SECONDS", 10),
		WriteTimeout: getEnvDurationSeconds("WRITE_TIMEOUT_SECONDS", 10),
	}
}
```

### What happens

1. Read `PORT`; fallback to `"8080"`.
2. Read `BASE_URL`; fallback to `"http://localhost:"+port`.
3. Parse read/write timeout env vars as seconds.
4. Return a fully typed `Config` value.

---

## 4) `getEnv()` explained

```go
func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
```

### Key Go syntax

```go
if value, ok := os.LookupEnv(key); ok && value != "" {
```

- `os.LookupEnv(key)` returns **two values**:
  - `value string`
  - `ok bool` (whether the key exists)
- `value, ok := ...` is Go’s “comma-ok” pattern.
- `;` splits:
  - setup statement (left)
  - condition check (right)

Node equivalent idea:

```js
const value = process.env[key]
return value && value !== "" ? value : fallback
```

---

## 5) `getEnvDurationSeconds()` explained

```go
func getEnvDurationSeconds(key string, fallback int) time.Duration {
	raw := getEnv(key, strconv.Itoa(fallback))
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		seconds = fallback
	}
	return time.Duration(seconds) * time.Second
}
```

### Step-by-step

1. Read env var as string (or fallback converted to string).
2. Convert string to int (`strconv.Atoi`).
3. If invalid or non-positive, use fallback.
4. Return a `time.Duration` in seconds.

Examples:
- `READ_TIMEOUT_SECONDS=15` -> `15s`
- `READ_TIMEOUT_SECONDS=abc` -> fallback `10s`
- `READ_TIMEOUT_SECONDS=0` -> fallback `10s`

---

## 6) Why this pattern is solid

- Safe defaults (app boots locally with no setup)
- Guardrails against invalid env input
- One centralized config loading path
- Typed config values across the app

---

## 7) Quick local test commands

```bash
# default behavior
go run ./cmd/server

# custom values
PORT=9090 BASE_URL=http://localhost:9090 READ_TIMEOUT_SECONDS=5 WRITE_TIMEOUT_SECONDS=20 go run ./cmd/server
```

If server starts and binds to expected port, config loading is working.

---

## 8) Junior-to-senior takeaway

When reading config code in Go, always check:

1. Where defaults are set.
2. How invalid input is handled.
3. Whether values are converted to the correct type.
4. Whether config is loaded once at startup.

This file does all four correctly for a solid starter service.
