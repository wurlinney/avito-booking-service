.PHONY: help test test-v test-cover test-integration test-e2e fmt fmt-check vet lint lint-install check build run clean deps mod-tidy mocks ci pre-commit load-test k6-install up down seed docker-restart docker-build docker-logs docker-ps docker-clean swagger

BINARY_NAME = service

.DEFAULT_GOAL := help

help:
	@echo "Available commands:"
	@echo "  make test              - Run unit tests"
	@echo "  make test-v            - Unit tests with verbose output"
	@echo "  make test-cover        - Test coverage by layer"
	@echo "  make test-integration  - Run integration tests (Docker required)"
	@echo "  make test-e2e          - Run E2E tests (Docker required)"
	@echo "  make fmt               - Format code"
	@echo "  make fmt-check         - Check code formatting"
	@echo "  make vet               - Run go vet"
	@echo "  make lint              - Run golangci-lint"
	@echo "  make lint-install      - Install golangci-lint"
	@echo "  make check             - All checks (fmt, vet, lint, test)"
	@echo "  make build             - Build binary"
	@echo "  make run               - Run application locally"
	@echo "  make clean             - Remove generated files"
	@echo "  make deps              - Install dependencies"
	@echo "  make mod-tidy          - Tidy go.mod"
	@echo "  make mocks             - Generate mocks (mockgen)"
	@echo "  make swagger           - Generate Swagger docs"
	@echo "  make ci                - CI pipeline (fmt, vet, lint, test, cover)"
	@echo "  make pre-commit        - Pre-commit checks (fmt, vet, test)"
	@echo "  make load-test         - Load testing with k6"
	@echo "  make k6-install        - Check k6 installation"
	@echo ""
	@echo "Docker commands:"
	@echo "  make up                - Start project with all dependencies"
	@echo "  make down              - Stop project"
	@echo "  make seed              - Seed database with test data"
	@echo "  make docker-restart    - Restart containers"
	@echo "  make docker-build      - Rebuild images"
	@echo "  make docker-logs       - Show container logs"
	@echo "  make docker-ps         - Show container status"
	@echo "  make docker-clean      - Stop and remove everything (incl. volumes)"

# === Testing ===

test:
	go test -short -timeout 30s ./... -count=1

test-v:
	go test -short -timeout 30s ./... -v -count=1

COVER_PKGS = ./internal/api/handler/... ./internal/infrastructure/middleware ./internal/domain/... ./internal/usecase/...

test-cover:
	go test -short -cover $(COVER_PKGS) -count=1
	go test -short -coverprofile=coverage.out $(COVER_PKGS) -count=1
	go tool cover -func=coverage.out

test-integration:
	@echo "Running integration tests..."
	go test -v -timeout 120s ./tests/integration/... -count=1

test-e2e:
	@echo "Running E2E tests..."
	go test -v -timeout 120s ./tests/e2e/... -count=1

# === Code quality ===

fmt:
	gofmt -w -s .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Код не отформатирован. Запустите: make fmt" && gofmt -l . && exit 1)

vet:
	go vet ./...

lint-install:
	@which golangci-lint > /dev/null || (echo "Установите golangci-lint: https://golangci-lint.run/welcome/install/" && exit 1)

lint: lint-install
	golangci-lint run ./...

check: fmt-check vet lint test

# === Build and run ===

build:
	go build -o $(BINARY_NAME) ./cmd/service

run:
	go run ./cmd/service/main.go

clean:
	rm -f $(BINARY_NAME) coverage.out

# === Dependencies ===

deps:
	go mod download
	go mod verify

mod-tidy:
	go mod tidy

mocks:
	go generate ./...

swagger:
	swag init -g cmd/service/main.go -o docs

# === CI ===

ci: fmt-check vet lint test test-cover

pre-commit: fmt-check vet test

# === Load testing ===

k6-install:
	@which k6 > /dev/null || (echo "Установите k6: https://grafana.com/docs/k6/latest/set-up/install-k6/" && exit 1)

load-test: k6-install
	@echo "Running load test..."
	@echo "Make sure the server is running at http://localhost:8080"
	k6 run loadtest/k6_load_test.js

# === Docker ===

up:
	docker compose up -d --build

down:
	docker compose down -v

seed:
	docker compose exec -T postgres psql -U booking -d booking_db -f /dev/stdin < migrations/seed.sql

docker-restart:
	docker compose restart

docker-build:
	docker compose build --no-cache

docker-logs:
	docker compose logs -f

docker-ps:
	docker compose ps

docker-clean:
	@echo "Stopping and removing containers, volumes and networks..."
	docker compose down -v --remove-orphans
