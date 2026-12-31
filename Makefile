WEB_DIR := ./web
DATA_DIR ?= ./data
LISTEN_ADDR ?= :3000

.PHONY: dev dev-web dev-api build test clean

dev:
	@$(MAKE) dev-api & $(MAKE) dev-web

dev-web:
	@cd $(WEB_DIR) && bun install && bun run dev -- --host 0.0.0.0

dev-api:
	@DATA_DIR=$(DATA_DIR) LISTEN_ADDR=$(LISTEN_ADDR) go run .

build:
	@cd $(WEB_DIR) && bun install --frozen-lockfile && bun run build
	@go build -o bin/weeklyreport .

test: check-backend
	@cd $(WEB_DIR) && bun run build

clean:
	@rm -rf bin

.PHONY: test-backend test-race backend-profile coverage check-backend install-hooks

test-backend:
	@go test -tags backendtest -count=1 ./...

test-race:
	@go test -tags backendtest -count=1 -race ./...

backend-profile:
	@go test -tags backendtest -count=1 -covermode=atomic -coverpkg=./... -coverprofile=coverage.out ./...

coverage: backend-profile
	@awk -f scripts/coverage.awk coverage.out
	@go tool cover -html=coverage.out -o coverage.html

check-backend: backend-profile
	@awk -v enforce=1 -f scripts/coverage.awk coverage.out

install-hooks:
	@git config --local core.hooksPath .githooks
