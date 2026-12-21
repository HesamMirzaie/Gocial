-include .envrc

DB_ADDR ?= postgres://admin:adminpassword@localhost/socialnetwork?sslmode=disable
export DB_ADDR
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
