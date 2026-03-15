# OpenClaw Multi-Agent Platform — System Architecture Blueprint

**Version:** 0.1.0
**Date:** 2026-03-15
**Author:** Agent Architect

---

## 1. High-Level Architecture

```
                    ┌─────────────────────────┐
                    │      API Gateway         │
                    │  (rate limit, routing,   │
                    │   auth middleware)        │
                    └────────────┬─────────────┘
                                 │
                    ┌────────────┴─────────────┐
                    │     Auth Service          │
                    │  (JWT, API keys, RBAC)    │
                    └────────────┬─────────────┘
                                 │
        ┌────────────────────────┼────────────────────────┐
        │                        │                        │
┌───────┴────────┐  ┌───────────┴──────────┐  ┌──────────┴─────────┐
│ Agent Manager  │  │  Task Scheduler      │  │ Communication Svc  │
│ Service        │  │  Service             │  │ (agent-to-agent)   │
│                │  │                      │  │                    │
│ - CRUD agents  │  │ - Task queue         │  │ - gRPC streams     │
│ - Lifecycle    │  │ - Priority routing   │  │ - Event bus        │
│ - Health check │  │ - Retry/timeout      │  │ - Pub/Sub          │
└───────┬────────┘  └───────────┬──────────┘  └──────────┬─────────┘
        │                       │                        │
        └───────────────────────┼────────────────────────┘
                                │
        ┌───────────────────────┼────────────────────────┐
        │                       │                        │
┌───────┴────────┐  ┌──────────┴───────────┐  ┌─────────┴──────────┐
│ Memory Service │  │  LLM Connector       │  │ Monitoring Service │
│                │  │                      │  │                    │
│ - Per-agent    │  │ - Multi-provider     │  │ - Prometheus       │
│ - Shared pool  │  │ - Rate limiting      │  │ - Structured logs  │
│ - Vector store │  │ - Token tracking     │  │ - Health checks    │
│ - Context mgmt │  │ - Fallback chains    │  │ - Alerting         │
└───────┬────────┘  └──────────┬───────────┘  └─────────┬──────────┘
        │                      │                        │
        └──────────────────────┼────────────────────────┘
                               │
              ┌────────────────┼────────────────┐
              │                │                │
        ┌─────┴─────┐  ┌──────┴──────┐  ┌──────┴──────┐
        │ PostgreSQL │  │    Redis    │  │   Object    │
        │ (primary)  │  │ (cache/mq) │  │   Storage   │
        └────────────┘  └─────────────┘  └─────────────┘
```

## 2. Service Definitions

### 2.1 API Gateway
- **Port:** 8080 (HTTP), 8443 (HTTPS)
- **Responsibilities:** Request routing, rate limiting, CORS, request/response transformation
- **Tech:** Go + chi/gin router + middleware chain
- **Upstream:** All internal services via gRPC

### 2.2 Auth Service
- **Port:** 50051 (gRPC)
- **Responsibilities:** JWT issuance/validation, API key management, RBAC
- **Storage:** PostgreSQL (users, roles, api_keys tables)
- **Cache:** Redis (token blacklist, session cache)

### 2.3 Agent Manager Service
- **Port:** 50052 (gRPC)
- **Responsibilities:** Agent CRUD, lifecycle management (start/stop/restart), health monitoring
- **Key Entities:** Agent, AgentConfig, AgentStatus
- **Storage:** PostgreSQL

### 2.4 Task Scheduler Service
- **Port:** 50053 (gRPC)
- **Responsibilities:** Task queue management, priority-based routing, retry/timeout policies, task dependencies
- **Queue:** Redis Streams (primary), PostgreSQL (persistence/audit)
- **Key Entities:** Task, TaskResult, TaskDependency

### 2.5 Memory Service
- **Port:** 50054 (gRPC)
- **Responsibilities:** Per-agent memory storage, shared memory pool, context window management
- **Storage:** PostgreSQL (structured), Redis (hot cache)
- **Future:** Vector store integration (pgvector) for semantic search

### 2.6 Communication Service
- **Port:** 50055 (gRPC)
- **Responsibilities:** Agent-to-agent messaging, event bus, pub/sub topics
- **Transport:** gRPC bidirectional streams + Redis Pub/Sub
- **Patterns:** Request/Reply, Fire-and-Forget, Broadcast

### 2.7 LLM Connector Service
- **Port:** 50056 (gRPC)
- **Responsibilities:** Multi-provider LLM access, rate limiting, token counting, fallback chains
- **Providers:** Anthropic (Claude), OpenAI, Ollama (local)
- **Features:** Request queuing, cost tracking, response caching

### 2.8 Monitoring Service
- **Port:** 50057 (gRPC), 9090 (Prometheus metrics)
- **Responsibilities:** Centralized logging, metrics collection, health aggregation, alerting
- **Tech:** Prometheus + structured logging (zerolog/zap)

## 3. Data Flow

### 3.1 Task Execution Flow
```
User Request
  → API Gateway (auth, rate limit)
    → Agent Manager (find/create agent)
      → Task Scheduler (queue task)
        → Communication Service (notify agent)
          → LLM Connector (call LLM if needed)
            → Memory Service (store context/result)
              → Task Scheduler (mark complete)
                → Communication Service (notify requester)
                  → API Gateway (response)
```

### 3.2 Agent-to-Agent Communication
```
Agent A
  → Communication Service (send message)
    → Redis Pub/Sub (route)
      → Communication Service (deliver)
        → Agent B (receive, process)
          → Communication Service (reply)
            → Agent A (receive reply)
```

## 4. Project Structure

```
openclaw-platform/
├── cmd/                          # Service entry points
│   ├── gateway/main.go
│   ├── auth/main.go
│   ├── agent-manager/main.go
│   ├── task-scheduler/main.go
│   ├── memory/main.go
│   ├── communication/main.go
│   ├── llm-connector/main.go
│   └── monitoring/main.go
├── internal/                     # Private packages
│   ├── gateway/
│   ├── auth/
│   ├── agent/
│   ├── task/
│   ├── memory/
│   ├── comm/
│   ├── llm/
│   └── monitor/
├── pkg/                          # Shared packages
│   ├── config/                   # Config loading (env/yaml)
│   ├── logger/                   # Structured logging
│   ├── middleware/                # Shared middleware
│   ├── errors/                   # Error types
│   └── models/                   # Shared domain models
├── proto/                        # gRPC proto definitions
│   ├── auth/v1/auth.proto
│   ├── agent/v1/agent.proto
│   ├── task/v1/task.proto
│   ├── memory/v1/memory.proto
│   ├── comm/v1/comm.proto
│   ├── llm/v1/llm.proto
│   └── monitor/v1/monitor.proto
├── migrations/                   # Database migrations
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile.gateway
│   │   ├── Dockerfile.auth
│   │   └── ...
│   ├── docker-compose.yml
│   └── k8s/
│       ├── namespace.yaml
│       ├── gateway-deployment.yaml
│       └── ...
├── configs/
│   ├── gateway.yaml
│   ├── auth.yaml
│   └── ...
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## 5. Database Schema (Core)

### agents
| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| name | VARCHAR(255) | Agent name |
| type | VARCHAR(50) | Agent type (dev, research, etc.) |
| status | VARCHAR(20) | active/inactive/error |
| config | JSONB | Agent configuration |
| created_at | TIMESTAMP | |
| updated_at | TIMESTAMP | |

### tasks
| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| agent_id | UUID | FK → agents |
| type | VARCHAR(50) | Task type |
| priority | INT | 0=low, 10=critical |
| status | VARCHAR(20) | pending/running/done/failed |
| input | JSONB | Task input data |
| output | JSONB | Task result data |
| parent_task_id | UUID | FK → tasks (for subtasks) |
| created_at | TIMESTAMP | |
| started_at | TIMESTAMP | |
| completed_at | TIMESTAMP | |

### agent_memory
| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| agent_id | UUID | FK → agents |
| key | VARCHAR(255) | Memory key |
| value | JSONB | Memory content |
| scope | VARCHAR(20) | private/shared |
| ttl | INTERVAL | Time to live (nullable) |
| created_at | TIMESTAMP | |
| updated_at | TIMESTAMP | |

### messages
| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| from_agent_id | UUID | FK → agents |
| to_agent_id | UUID | FK → agents (nullable for broadcast) |
| topic | VARCHAR(255) | Message topic/channel |
| payload | JSONB | Message content |
| status | VARCHAR(20) | sent/delivered/read |
| created_at | TIMESTAMP | |

## 6. gRPC Service Contracts (Summary)

### AgentService
```protobuf
service AgentService {
  rpc CreateAgent(CreateAgentRequest) returns (Agent);
  rpc GetAgent(GetAgentRequest) returns (Agent);
  rpc ListAgents(ListAgentsRequest) returns (ListAgentsResponse);
  rpc UpdateAgent(UpdateAgentRequest) returns (Agent);
  rpc DeleteAgent(DeleteAgentRequest) returns (Empty);
  rpc StartAgent(StartAgentRequest) returns (AgentStatus);
  rpc StopAgent(StopAgentRequest) returns (AgentStatus);
  rpc GetAgentHealth(GetAgentHealthRequest) returns (HealthResponse);
}
```

### TaskService
```protobuf
service TaskService {
  rpc CreateTask(CreateTaskRequest) returns (Task);
  rpc GetTask(GetTaskRequest) returns (Task);
  rpc ListTasks(ListTasksRequest) returns (ListTasksResponse);
  rpc CancelTask(CancelTaskRequest) returns (Task);
  rpc StreamTaskUpdates(StreamTaskRequest) returns (stream TaskUpdate);
}
```

### MemoryService
```protobuf
service MemoryService {
  rpc Set(SetMemoryRequest) returns (Memory);
  rpc Get(GetMemoryRequest) returns (Memory);
  rpc Delete(DeleteMemoryRequest) returns (Empty);
  rpc Search(SearchMemoryRequest) returns (SearchMemoryResponse);
  rpc ListByAgent(ListMemoryRequest) returns (ListMemoryResponse);
}
```

### CommunicationService
```protobuf
service CommunicationService {
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);
  rpc Subscribe(SubscribeRequest) returns (stream Message);
  rpc Broadcast(BroadcastRequest) returns (BroadcastResponse);
  rpc GetHistory(GetHistoryRequest) returns (GetHistoryResponse);
}
```

### LLMService
```protobuf
service LLMService {
  rpc Complete(CompleteRequest) returns (CompleteResponse);
  rpc StreamComplete(CompleteRequest) returns (stream CompleteChunk);
  rpc ListProviders(Empty) returns (ListProvidersResponse);
  rpc GetUsage(GetUsageRequest) returns (UsageResponse);
}
```

## 7. Deployment Architecture

```
┌─────────────────────────────────────────────┐
│              Docker Compose / K8s           │
│                                             │
│  ┌─────────┐  ┌──────┐  ┌──────────────┐   │
│  │ Gateway  │  │ Auth │  │ Agent Manager│   │
│  │ :8080    │  │:50051│  │ :50052       │   │
│  └─────────┘  └──────┘  └──────────────┘   │
│                                             │
│  ┌──────────┐  ┌────────┐  ┌───────────┐   │
│  │ Task Svc │  │ Memory │  │ Comm Svc  │   │
│  │ :50053   │  │ :50054 │  │ :50055    │   │
│  └──────────┘  └────────┘  └───────────┘   │
│                                             │
│  ┌──────────┐  ┌──────────┐                 │
│  │ LLM Svc  │  │ Monitor  │                 │
│  │ :50056   │  │ :50057   │                 │
│  └──────────┘  └──────────┘                 │
│                                             │
│  ┌────────────┐  ┌───────┐  ┌───────────┐  │
│  │ PostgreSQL │  │ Redis │  │ Prometheus│  │
│  │ :5432      │  │ :6379 │  │ :9090     │  │
│  └────────────┘  └───────┘  └───────────┘  │
└─────────────────────────────────────────────┘
```

## 8. Build Order (Recommended Phases)

### Phase 1 — Foundation (Week 1-2)
1. Project scaffolding (go.mod, Makefile, project structure)
2. Proto definitions (all .proto files)
3. Shared packages (config, logger, errors)
4. PostgreSQL migrations (core tables)
5. Docker Compose (PostgreSQL + Redis)

### Phase 2 — Core Services (Week 3-4)
1. Auth Service (JWT, API keys)
2. API Gateway (routing, auth middleware)
3. Agent Manager Service (CRUD, lifecycle)

### Phase 3 — Orchestration (Week 5-6)
1. Task Scheduler Service
2. Communication Service
3. Memory Service

### Phase 4 — Intelligence (Week 7-8)
1. LLM Connector Service
2. Monitoring Service
3. Integration testing

### Phase 5 — Polish (Week 9-10)
1. K8s manifests
2. CI/CD pipeline
3. Documentation
4. Load testing

## 9. Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Inter-service comm | gRPC | Type-safe, streaming support, code generation |
| Message queue | Redis Streams | Already using Redis, good enough for initial scale |
| Database | PostgreSQL + JSONB | Flexible schema with relational guarantees |
| Auth | JWT + API Keys | Standard, stateless, easy to validate |
| Config | YAML + env vars | 12-factor app, environment-specific overrides |
| Logging | zerolog | Fastest structured logger for Go |
| Project layout | Standard Go layout | Well-known, easy for team to navigate |

## 10. Non-Functional Requirements

- **Latency:** API Gateway → service round-trip < 100ms (p99)
- **Throughput:** 1000 req/s per service instance
- **Availability:** 99.9% uptime target
- **Scalability:** Horizontal scaling via K8s replicas
- **Security:** TLS between services, JWT auth, input validation

---

_This is a living document. Will be updated as design decisions evolve._
