-include .env

MIGRATIONS_DIR = db/migrations

.PHONY: dev init env-check tools deps \
	build run test check fmt tidy update update-patch swagger sqlc \
	migrate-up migrate-down migrate-status migrate-new \
	docker-build docker-up docker-down docker-logs docker-clean

# ---- Main ----

dev: init run

init: env-check tools deps docker-up migrate-up sqlc swagger
	@echo "init done"

env-check:
	@test -f .env || (echo "ERROR: .env not found. Run: cp .env.example .env" && exit 1)

tools:
	@command -v goose >/dev/null 2>&1 || go install github.com/pressly/goose/v3/cmd/goose@latest
	@command -v sqlc >/dev/null 2>&1 || go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@command -v swag >/dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@latest

deps:
	go mod download

# ---- Go ----

build:
	go build ./...

run:
	go run .

test:
	go test ./...

check:
	go vet ./...
	go test ./...
	go build ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

swagger:
	swag init

sqlc:
	sqlc generate

update:
	go get -u -t ./...
	go mod tidy
	go test ./...
	go build ./...

update-patch:
	go get -u=patch -t ./...
	go mod tidy
	go test ./...
	go build ./...

# ---- Migrations (Goose) ----

migrate-up:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_CREDS)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_CREDS)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DB_CREDS)" status

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	goose -dir $(MIGRATIONS_DIR) -s create $(name) sql

# ---- Docker ----

docker-build:
	docker compose build

docker-up:
	docker compose up -d --wait

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

docker-clean:
	docker compose down -v