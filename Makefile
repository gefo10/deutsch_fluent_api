.PHONY: build test lint run migrate-up migrate-down generate clean docker-build docker-run docker-down

# Variables
BINARY_NAME=server
DATABASE_URL?=postgres://sprachfreund:sprachfreund@localhost:5432/sprachfreund?sslmode=disable

## build: Compile the API server binary
build:
	go build -o bin/$(BINARY_NAME) ./cmd/server

## test: Run all tests
test:
	go test ./... -v -race -count=1

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## run: Run the API server locally
run:
	go run ./cmd/server

## migrate-up: Run all pending database migrations
migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

## migrate-down: Roll back the last database migration
migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down

## generate: Regenerate code from OpenAPI spec
generate:
	oapi-codegen --config .oapi-codegen.yaml api/openapi.yaml

## clean: Remove build artifacts
clean:
	rm -rf bin/

## docker-up: Start Docker Compose services (Postgres + Redis only, no API build)
docker-up:
	docker compose up -d postgres redis

## docker-build: Build the API Docker image
docker-build:
	docker build -t sprachfreund-api .

## docker-run: Build and start the full stack (API + Postgres + Redis)
docker-run:
	docker compose up --build

## docker-down: Stop and remove all Docker Compose containers
docker-down:
	docker compose down

## help: Show this help message
help:
	@grep -E '^## ' Makefile | sed 's/## //' | column -t -s ':'
