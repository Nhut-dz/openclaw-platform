.PHONY: all build test lint fmt proto clean run docker-build

SERVICES := apigateway agentmanager taskscheduler memory communication llmconnector auth monitoring
SERVICE ?= apigateway
BINARY_DIR := bin
GO := go

all: build

build:
	@echo "Building all services..."
	@for svc in $(SERVICES); do \
		echo "  Building $$svc..."; \
		$(GO) build -o $(BINARY_DIR)/$$svc ./cmd/$$svc; \
	done

build-service:
	@echo "Building $(SERVICE)..."
	$(GO) build -o $(BINARY_DIR)/$(SERVICE) ./cmd/$(SERVICE)

run:
	@echo "Running $(SERVICE)..."
	$(GO) run ./cmd/$(SERVICE)

test:
	$(GO) test ./... -v -race -cover

test-coverage:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html

lint:
	@echo "Running linter..."
	@# TODO: Add golangci-lint once dependencies are set up
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...
	@# TODO: Add goimports once dependencies are set up

proto:
	@echo "Generating gRPC stubs..."
	@# TODO: Add protoc commands once proto files are finalized
	@echo "Proto generation not yet configured"

clean:
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html

docker-build:
	@for svc in $(SERVICES); do \
		echo "Building Docker image for $$svc..."; \
		docker build -f deployments/docker/Dockerfile --build-arg SERVICE=$$svc -t openclaw/$$svc:latest .; \
	done

docker-up:
	docker compose up -d

docker-down:
	docker compose down
