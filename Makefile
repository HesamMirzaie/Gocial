-include .env

DB_ADDR ?= postgres://admin:adminpassword@localhost:5433/socialnetwork?sslmode=disable
export DB_ADDR ADDR EXTERNAL_URL FRONTEND_URL CORS_ALLOWED_ORIGIN TRUSTED_PROXIES
export DB_MAX_OPEN_CONNS DB_MAX_IDLE_TIME ENV
export REDIS_ENABLED REDIS_ADDR REDIS_PW REDIS_DB
export AUTH_TOKEN_SECRET AUTH_BASIC_USER AUTH_BASIC_PASS
export FROM_EMAIL SENDGRID_API_KEY MAILTRAP_API_KEY
MIGRATIONS_PATH = ./cmd/migrate/migrations

.PHONY: run test test-integration build migration migrate-up migrate-down seed sqlc sqlc-check gen-docs
run:
	go run ./cmd/api

test:
	go test ./...

test-integration:
	go test -count=1 -run Integration ./internal/...

build:
	go build ./...

migration:
	migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	migrate -path=$(MIGRATIONS_PATH) -database="$(DB_ADDR)" up

migrate-down:
	migrate -path=$(MIGRATIONS_PATH) -database="$(DB_ADDR)" down $(filter-out $@,$(MAKECMDGOALS))

seed:
	go run ./cmd/migrate/seed

sqlc:
	sqlc generate

sqlc-check:
	sqlc diff
	sqlc vet

gen-docs:
	go run github.com/swaggo/swag/cmd/swag@v1.16.3 init -g main.go -d cmd/api,internal/handler,internal/store
