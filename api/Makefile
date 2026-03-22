# Database
DB_URL ?= postgres://admin:admin@localhost:5432/docuform?sslmode=disable
GOOSE := $(shell go env GOPATH)/bin/goose

# Application
.PHONY: run build test watch

watch:
	go run cmd/api/main.go

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

# Database migrations (using goose)
.PHONY: migrate-up migrate-down migrate-status migrate-create migrate-reset

migrate-up:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" up

migrate-down:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" down

migrate-status:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" status

migrate-create:
	@read -p "Migration name: " name; \
	$(GOOSE) -dir migrations create $$name sql

migrate-reset:
	$(GOOSE) -dir migrations postgres "$(DB_URL)" reset

# Development helpers
.PHONY: dev

dev: migrate-up run