.PHONY: run test test-integration db-up db-down migrate-up migrate-down tidy

DATABASE_URL ?= postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable
TEST_DATABASE_URL ?= postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable

run:
	go run ./cmd/api

test:
	go test ./...

test-integration:
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./internal/integration -v

db-up:
	docker compose up -d postgres
	docker compose run --rm migrate

db-down:
	docker compose down

migrate-up:
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "$(DATABASE_URL)" up; \
	else \
		echo "migrate CLI not found. Install github.com/golang-migrate/migrate or apply SQL files manually."; \
		exit 1; \
	fi

migrate-down:
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "$(DATABASE_URL)" down 1; \
	else \
		echo "migrate CLI not found. Install github.com/golang-migrate/migrate or apply SQL files manually."; \
		exit 1; \
	fi

tidy:
	go mod tidy
