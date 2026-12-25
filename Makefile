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

test:
	@go test ./...
	@cd $(WEB_DIR) && bun run build

clean:
	@rm -rf bin
