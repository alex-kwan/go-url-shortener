APP_NAME=go-url-shortener

.PHONY: help tidy run build test up down logs docker-build migrate-up migrate-down deploy

help:
	@echo "Targets:"
	@echo "  tidy          - Download and tidy Go modules"
	@echo "  run           - Run API locally"
	@echo "  build         - Build server binary"
	@echo "  test          - Run all tests"
	@echo "  up            - Start app + postgres + redis via docker compose"
	@echo "  down          - Stop compose stack"
	@echo "  logs          - Tail compose logs"
	@echo "  docker-build  - Build Docker image"
	@echo "  migrate-up    - Run SQL migrations up (requires DATABASE_URL)"
	@echo "  migrate-down  - Run SQL migrations down (requires DATABASE_URL)"
	@echo "  deploy        - Deploy to Fly.io (requires flyctl + auth)"

tidy:
	go mod tidy

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f

docker-build:
	docker build -t $(APP_NAME):dev .

migrate-up:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is required" && exit 1)
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir ./migrations postgres "$(DATABASE_URL)" up

migrate-down:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is required" && exit 1)
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir ./migrations postgres "$(DATABASE_URL)" down

deploy:
	@command -v flyctl >/dev/null 2>&1 || (echo "flyctl is required" && exit 1)
	flyctl deploy --remote-only
