# Go → Node/TypeScript Study Guide (for this project)

This guide maps the current Go URL shortener to equivalent Node/TypeScript patterns so you can understand both mental models.

---

## 1) Architecture Mapping

## Go files in this repo
- `cmd/server/main.go` → app bootstrap + graceful shutdown
- `internal/config/config.go` → env config + defaults + parsing
- `internal/http/router.go` → routes, middleware, handlers, status mapping
- `internal/service/url_service.go` → business logic + in-memory store

## Node/TS equivalent folders (conceptual)
- `src/server.ts`
- `src/config.ts`
- `src/http/router.ts`
- `src/service/urlService.ts`

---

## 2) `main.go` → `server.ts`

### Go responsibilities
- load config
- create logger
- build service + router
- start server
- listen for SIGINT/SIGTERM
- graceful shutdown with timeout

### Node/TS equivalent (Express-style)

```ts
import express from "express";
import http from "node:http";
import { loadConfig } from "./config";
import { createRouter } from "./http/router";
import { InMemoryURLService } from "./service/urlService";

const config = loadConfig();
const app = express();
const service = new InMemoryURLService();

app.use(express.json());
app.use(createRouter(service));

const server = http.createServer(app);
server.listen(config.port, () => {
	console.log("starting server", { port: config.port });
});

const shutdown = () => {
	console.log("shutting down server");
	const timeout = setTimeout(() => process.exit(1), 10_000);
	server.close(() => {
		clearTimeout(timeout);
		process.exit(0);
	});
};

process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
```

### Key mapping
- Go `go func(){...}` + channel signals ↔ Node `process.on("SIGINT")`
- Go `server.Shutdown(ctx)` ↔ Node `server.close(...)` with your own timeout

---

## 3) `config.go` → `config.ts`

### Go behavior
- `getEnv` returns fallback when missing/empty
- timeout values parsed from seconds
- returns typed `Config`

### Node/TS equivalent

```ts
type Config = {
	port: string;
	baseURL: string;
	readTimeoutMs: number;
	writeTimeoutMs: number;
};

function getEnv(key: string, fallback: string): string {
	const value = process.env[key];
	return value && value !== "" ? value : fallback;
}

function getEnvDurationSeconds(key: string, fallback: number): number {
	const raw = getEnv(key, String(fallback));
	const parsed = Number.parseInt(raw, 10);
	if (!Number.isFinite(parsed) || parsed <= 0) return fallback * 1000;
	return parsed * 1000;
}

export function loadConfig(): Config {
	const port = getEnv("PORT", "8080");
	return {
		port,
		baseURL: getEnv("BASE_URL", `http://localhost:${port}`),
		readTimeoutMs: getEnvDurationSeconds("READ_TIMEOUT_SECONDS", 10),
		writeTimeoutMs: getEnvDurationSeconds("WRITE_TIMEOUT_SECONDS", 10),
	};
}
```

---

## 4) `router.go` → Express router

### Go behavior
- middleware stack: request id, real ip, panic recover, timeout
- routes:
	- `GET /healthz`
	- `GET /readyz`
	- `GET /metrics`
	- `POST /api/v1/shorten`
	- `GET /:code`
- maps service errors to HTTP status codes

### Node/TS equivalent

```ts
import { Router, type Request, type Response } from "express";
import type { URLService } from "../service/urlService";

export function createRouter(service: URLService) {
	const router = Router();

	router.get("/healthz", (_req, res) => {
		res.status(200).json({ status: "ok" });
	});

	router.get("/readyz", (_req, res) => {
		res.status(200).json({ status: "ready" });
	});

	router.post("/api/v1/shorten", (req: Request, res: Response) => {
		try {
			const { url, custom_alias, expires_at } = req.body ?? {};
			const expiresAt = parseOptionalDate(expires_at);
			const record = service.create({
				originalURL: url,
				customAlias: custom_alias,
				expiresAt,
			});

			const base = `${req.protocol}://${req.get("host")}`;
			res.status(201).json({
				code: record.code,
				short_url: `${base}/${record.code}`,
				original_url: record.originalURL,
				expires_at: record.expiresAt?.toISOString(),
			});
		} catch (err: any) {
			if (err.code === "ERR_INVALID_URL" || err.code === "ERR_INVALID_ALIAS" || err.code === "ERR_INVALID_EXPIRY") {
				return res.status(400).json({ error: err.message });
			}
			if (err.code === "ERR_ALIAS_EXISTS") {
				return res.status(409).json({ error: err.message });
			}
			return res.status(500).json({ error: "failed to create short url" });
		}
	});

	router.get("/:code", (req, res) => {
		try {
			const record = service.resolve(req.params.code);
			res.redirect(302, record.originalURL);
		} catch (err: any) {
			if (err.code === "ERR_NOT_FOUND") return res.sendStatus(404);
			if (err.code === "ERR_EXPIRED") return res.status(410).json({ error: "short url expired" });
			return res.status(500).json({ error: "failed to resolve short url" });
		}
	});

	return router;
}

function parseOptionalDate(value?: string): Date | undefined {
	if (!value || value.trim() === "") return undefined;
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) throw Object.assign(new Error("invalid expires_at; expected RFC3339"), { code: "ERR_INVALID_EXPIRY" });
	return date;
}
```

### Key mapping
- Go struct tags `json:"custom_alias,omitempty"` ↔ TS object keys + optional fields
- Go `errors.Is(...)` branching ↔ error code/class branching

---

## 5) `url_service.go` → TS service class

### Go behavior
- in-memory map for code → URL record
- validates URL + alias
- generates base62 code with crypto randomness
- updates click count + last accessed
- protected by `sync.RWMutex`

### Node/TS equivalent

```ts
import crypto from "node:crypto";

const aliasPattern = /^[a-zA-Z0-9_-]{4,32}$/;
const base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";

export type URLRecord = {
	code: string;
	originalURL: string;
	createdAt: Date;
	expiresAt?: Date;
	clickCount: number;
	lastAccessedAt?: Date;
};

export type CreateURLInput = {
	originalURL: string;
	customAlias?: string;
	expiresAt?: Date;
};

export interface URLService {
	create(input: CreateURLInput): URLRecord;
	resolve(code: string): URLRecord;
}

export class InMemoryURLService implements URLService {
	private urls = new Map<string, URLRecord>();

	create(input: CreateURLInput): URLRecord {
		if (!isValidURL(input.originalURL)) throw err("ERR_INVALID_URL", "invalid url");
		if (input.expiresAt && input.expiresAt.getTime() < Date.now()) throw err("ERR_INVALID_EXPIRY", "invalid expiry");

		const code = input.customAlias && input.customAlias !== ""
			? input.customAlias
			: generateCode(7);

		if (input.customAlias && !aliasPattern.test(input.customAlias)) {
			throw err("ERR_INVALID_ALIAS", "invalid alias");
		}
		if (this.urls.has(code)) throw err("ERR_ALIAS_EXISTS", "alias already exists");

		const record: URLRecord = {
			code,
			originalURL: input.originalURL.trim(),
			createdAt: new Date(),
			expiresAt: input.expiresAt,
			clickCount: 0,
		};

		this.urls.set(code, record);
		return record;
	}

	resolve(code: string): URLRecord {
		const record = this.urls.get(code);
		if (!record) throw err("ERR_NOT_FOUND", "short code not found");
		if (record.expiresAt && Date.now() > record.expiresAt.getTime()) {
			throw err("ERR_EXPIRED", "short code expired");
		}

		record.clickCount += 1;
		record.lastAccessedAt = new Date();
		this.urls.set(code, record);
		return record;
	}
}

function isValidURL(raw: string): boolean {
	try {
		const parsed = new URL(raw.trim());
		return parsed.protocol === "http:" || parsed.protocol === "https:";
	} catch {
		return false;
	}
}

function generateCode(length: number): string {
	let out = "";
	for (let i = 0; i < length; i++) {
		const index = crypto.randomInt(0, base62.length);
		out += base62[index];
	}
	return out;
}

function err(code: string, message: string) {
	return Object.assign(new Error(message), { code });
}
```

### Concurrency note
- Go uses `sync.RWMutex` because many goroutines can access shared map concurrently.
- Node JS runs JS on a single-threaded event loop, so in-memory map writes are typically safe without explicit mutexes in this simple case.

---

## 6) Go syntax to Node equivalents (quick table)

- `Type{Field: value}` → object literal `{ field: value }` (typed in TS)
- `&Type{...}` → reference/pointer semantics (JS objects are reference by default)
- `value, ok := map[key]` → `const value = map.get(key); const ok = value !== undefined`
- `defer fn()` → `try/finally { fn(); }` pattern
- `errors.Is(err, ErrX)` → `err.code === "ERR_X"` or `instanceof`
- `func (r *Router) method(...)` → class method or closure using captured variables
- `time.Duration` → number milliseconds in Node

---

## 7) Practical way to learn both fast

1. Pick one Go function (e.g., `Resolve`) and rewrite it in TS.
2. Keep behavior identical (same validation, same errors, same status mappings).
3. Write one test in Go and one in Node for the same scenario.
4. Compare how each runtime handles concurrency/shutdown/timeouts.

If behavior matches in both languages, your understanding is strong.

---

## 8) Important caveat in this scaffold

Both versions shown here are in-memory service examples. They are great for learning architecture and flow, but production behavior should move to:
- Postgres for persistence
- Redis for cache/rate-limit paths

That upgrade is the same idea in either language: keep handlers thin and swap service/storage implementation.
