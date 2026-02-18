# go-url-shortener

Go URL shortener scaffold with health endpoints, shorten/redirect API, Docker Compose, migrations, and Fly.io deployment config.

## Prerequisites

- Go 1.25+
- Docker + Docker Compose
- Fly CLI (`flyctl`) for deployment

## Quick Start

1. Install dependencies:

```bash
make tidy
```

2. Run locally:

```bash
make run
```

3. Test and build:

```bash
make test
make build
```

## Run Full Stack with Docker

```bash
make up
```

This starts:
- App on `http://localhost:8080`
- Postgres on `localhost:5432`
- Redis on `localhost:6379`

Stop stack:

```bash
make down
```

## API Endpoints

- `GET /healthz`
- `GET /readyz`
- `GET /metrics`
- `POST /api/v1/shorten`
- `GET /{code}`

Example shorten request:

```bash
curl -X POST http://localhost:8080/api/v1/shorten \
	-H "Content-Type: application/json" \
	-d '{"url":"https://example.com/long/path"}'
```

## Migrations

Run migrations up/down with `DATABASE_URL` set:

```bash
DATABASE_URL='postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable' make migrate-up
DATABASE_URL='postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable' make migrate-down
```

## Deploy to Fly.io

1. Install and authenticate Fly CLI.
2. Set app secrets as needed.
3. Deploy:

```bash
make deploy
```

`fly.toml` is included and can be adjusted for your app name/region.