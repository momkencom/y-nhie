.PHONY: test vet fmt-check check run db-up db-down migrate-up migrate-down migrate-status

DATABASE_URL ?= postgres://y_nhie:local-development-only@127.0.0.1:5432/y_nhie?sslmode=disable
GOOSE_VERSION ?= v3.24.1

test:
	go test -race -cover ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)"

check: fmt-check vet test

run:
	go run ./cmd/api

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(DATABASE_URL)" down

migrate-status:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(DATABASE_URL)" status
