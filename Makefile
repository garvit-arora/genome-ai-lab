.PHONY: bootstrap test test-integration vet build infra-up infra-down dev ingest

bootstrap:
	go mod download

test:
	go test ./...

test-integration:
	go test -count=1 -run TestMigrateDisposablePostgres ./internal/db

vet:
	go vet ./...

build:
	go build -o .local/bin/research-api ./cmd/api
	go build -o .local/bin/research-ingest ./cmd/ingest

infra-up:
	docker compose --env-file .env -f infra/compose/compose.yaml up -d --wait

infra-down:
	docker compose --env-file .env -f infra/compose/compose.yaml down

dev:
	go run ./cmd/api

ingest:
	go run ./cmd/ingest

