# OpenClaw Multi-Agent Platform

A multi-agent orchestration platform built with Go, gRPC, Redis, and PostgreSQL.

## Architecture

The platform is composed of the following microservices:

| Service | Description | Port |
|---------|-------------|------|
| API Gateway | External-facing HTTP/gRPC gateway, routes requests to internal services | 8080 |
| Agent Manager | Manages agent lifecycle, registration, and state | 8081 |
| Task Scheduler | Distributes and schedules tasks across agents | 8082 |
| Memory Service | Provides persistent and short-term memory for agents | 8083 |
| Communication Service | Handles inter-agent messaging and event streaming | 8084 |
| LLM Connector | Abstracts LLM provider APIs (OpenAI, Anthropic, etc.) | 8085 |
| Authentication | Handles API keys, JWT tokens, and RBAC | 8086 |
| Monitoring | Collects metrics, traces, and health checks | 8087 |

## Project Layout

```
openclaw-platform/
  cmd/                  # Service entry points
  internal/             # Private application code per service
  pkg/                  # Shared libraries (config, logger, etc.)
  api/proto/            # gRPC protocol buffer definitions
  configs/              # Configuration templates
  deployments/
    docker/             # Dockerfiles per service
    k8s/                # Kubernetes manifests
  scripts/              # Build and development scripts
```

## Prerequisites

- Go 1.22+
- Docker and Docker Compose
- Protocol Buffers compiler (protoc)
- PostgreSQL 16+
- Redis 7+

## Quick Start

```bash
# Start infrastructure
docker compose up -d

# Build all services
make build

# Run a specific service
make run SERVICE=apigateway

# Run tests
make test
```

## Development

```bash
# Generate gRPC stubs
make proto

# Lint
make lint

# Format
make fmt
```

## License

Proprietary - OpenClaw
