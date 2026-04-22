.PHONY: all proto build run server dev dev-frontend dev-backend clean setup-dev help test coverage

PROTO_DIR = protos
PB_DIR = pb
BINARY_NAME = server

all: build

help:
	@echo "Available targets:"
	@echo "  all               - Build production binary (default)"
	@echo "  proto             - Generate Go and TypeScript protobufs"
	@echo "  proto-go          - Generate Go protobufs only"
	@echo "  proto-web         - Generate TypeScript protobufs only"
	@echo "  build             - Build production binary with embedded UI"
	@echo "  run               - Build and run production server"
	@echo "  server            - Build and start production server"
	@echo "  dev               - Run both frontend and backend in dev mode"
	@echo "  dev-frontend      - Run frontend dev server only (Vite)"
	@echo "  dev-backend       - Run backend dev server only (Air hot reload)"
	@echo "  setup-dev         - Install development dependencies"
	@echo "  test              - Run all tests"
	@echo "  coverage          - Run tests with coverage report"
	@echo "  test-integration  - Run integration tests"
	@echo "  clean             - Clean up generated files and binaries"
	@echo "  help              - Show this help message"
	@echo ""
	@echo "Development workflow:"
	@echo "  make dev          - Start both frontend (:5173) and backend (:8000)"
	@echo "  npm run dev       - Start frontend dev server only"
	@echo "  make dev-backend  - Start backend dev server only"
	@echo ""
	@echo "Production workflow:"
	@echo "  make build        - Build production binary with embedded UI"
	@echo "  ./server          - Run production server"

proto-go:
	@echo "Generating Go protobufs..."
	@mkdir -p $(PB_DIR)
	@rm -f $(PB_DIR)/*.pb.go
	@rm -rf $(PB_DIR)/v2/v2connect
	export PATH="$(PATH):$$(go env GOPATH)/bin" && \
	protoc -I. --go_out=$(PB_DIR) --go_opt=paths=source_relative \
		--connect-go_out=$(PB_DIR) --connect-go_opt=paths=source_relative \
		$(PROTO_DIR)/*.proto $(PROTO_DIR)/v2/*.proto && \
	mv $(PB_DIR)/protos/*.pb.go $(PB_DIR)/ && \
	mv $(PB_DIR)/protos/v2/*.pb.go $(PB_DIR)/v2/ && \
	mv $(PB_DIR)/protos/v2/v2connect $(PB_DIR)/v2/ && \
	rm -rf $(PB_DIR)/protos

PB_WEB_DIR = ui/src/gen

proto-web:
	@echo "Generating Web protobufs..."
	@mkdir -p $(PB_WEB_DIR)
	@rm -rf $(PB_WEB_DIR)/*
	export PATH="$(PATH):$(PWD)/ui/node_modules/.bin" && \
	protoc -I. --es_out=$(PB_WEB_DIR) --es_opt=target=ts \
		--connect-es_out=$(PB_WEB_DIR) --connect-es_opt=target=ts \
		$(PROTO_DIR)/*.proto $(PROTO_DIR)/v2/*.proto

proto: proto-go proto-web

build: proto
	@echo "Building application..."
	@echo "Building UI..."
	cd ui && npm run build
	@echo "Building Go binary with embedded UI..."
	go mod tidy
	go build -o $(BINARY_NAME) .

run: build
	@echo "Running application..."
	./$(BINARY_NAME)

server: build
	@echo "Starting server..."
	./$(BINARY_NAME)

setup-dev:
	@echo "Installing development dependencies..."
	@export PATH="$$PATH:$$(go env GOPATH)/bin"; \
	if ! command -v air >/dev/null 2>&1; then \
		echo "Installing air for Go hot reload..."; \
		go install github.com/air-verse/air@latest; \
	fi
	@echo "Installing UI dependencies..."
	@cd ui && npm install
	@echo "Configuring Genkit..."
	@if command -v genkit >/dev/null 2>&1; then \
		genkit config set updateNotificationsOptOut true || true; \
	else \
		echo "Genkit CLI not found - skipping notification config"; \
	fi

dev-frontend:
	@echo "Starting frontend development server..."
	@cd ui && npm run dev

dev-backend: setup-dev
	@echo "Starting backend development server with hot reload..."
	@export PATH="$$PATH:$$(go env GOPATH)/bin" && air

dev: setup-dev
	@echo "Starting full development environment..."
	@echo "  Frontend: http://localhost:5173"
	@echo "  Backend:  http://localhost:8000"
	@echo "  Press Ctrl+C to stop both servers"
	@echo ""
	@(export PATH="$$PATH:$$(go env GOPATH)/bin"; \
	air & \
	AIR_PID=$$!; \
	cd ui && npm run dev & \
	FRONTEND_PID=$$!; \
	trap "kill $$AIR_PID $$FRONTEND_PID 2>/dev/null; exit 0" INT TERM; \
	wait)

test:
	@echo "Running tests..."
	go test -v ./...

coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	@go tool cover -func=coverage.out | tail -1

test-integration:
	@echo "Running integration tests..."
	@go test -v -tags=integration ./plugins/integration/...

clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f $(PB_DIR)/*.pb.go
	rm -f coverage.out coverage.html

