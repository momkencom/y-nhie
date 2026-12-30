.PHONY: test vet fmt-check check run db-up db-down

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
