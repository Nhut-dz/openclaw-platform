# gRPC Service Contracts — Detailed Proto Definitions

**Version:** 0.1.0
**Date:** 2026-03-15
**Author:** Agent Architect

---

## 1. Common Types (common/v1/common.proto)

```protobuf
syntax = "proto3";
package openclaw.common.v1;

import "google/protobuf/timestamp.proto";

message Pagination {
  int32 page = 1;
  int32 page_size = 2;
}

message PaginationResponse {
  int32 total = 1;
  int32 page = 2;
  int32 page_size = 3;
  bool has_next = 4;
}

message Error {
  string code = 1;
  string message = 2;
  map<string, string> details = 3;
}
```

## 2. Auth Service (auth/v1/auth.proto)

```protobuf
syntax = "proto3";
package openclaw.auth.v1;

import "google/protobuf/timestamp.proto";

service AuthService {
  // Token management
  rpc Login(LoginRequest) returns (TokenResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (TokenResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc RevokeToken(RevokeTokenRequest) returns (RevokeTokenResponse);

  // API Key management
  rpc CreateAPIKey(CreateAPIKeyRequest) returns (APIKey);
  rpc ListAPIKeys(ListAPIKeysRequest) returns (ListAPIKeysResponse);
  rpc RevokeAPIKey(RevokeAPIKeyRequest) returns (RevokeAPIKeyResponse);
}

message LoginRequest {
  string username = 1;
  string password = 2;
}

message TokenResponse {
  string access_token = 1;
  string refresh_token = 2;
  int64 expires_in = 3;
  string token_type = 4; // "Bearer"
}

message RefreshTokenRequest {
  string refresh_token = 1;
}

message ValidateTokenRequest {
  string token = 1;
}

message ValidateTokenResponse {
  bool valid = 1;
  string user_id = 2;
  repeated string roles = 3;
  google.protobuf.Timestamp expires_at = 4;
}

message RevokeTokenRequest {
  string token = 1;
}

message RevokeTokenResponse {
  bool success = 1;
}

message CreateAPIKeyRequest {
  string name = 1;
  repeated string scopes = 2;
  google.protobuf.Timestamp expires_at = 3; // optional
}

message APIKey {
  string id = 1;
  string name = 2;
  string key = 3; // only returned on creation
  repeated string scopes = 4;
  google.protobuf.Timestamp created_at = 5;
  google.protobuf.Timestamp expires_at = 6;
}

message ListAPIKeysRequest {
  string user_id = 1;
}

message ListAPIKeysResponse {
  repeated APIKey keys = 1;
}

message RevokeAPIKeyRequest {
  string key_id = 1;
}

message RevokeAPIKeyResponse {
  bool success = 1;
}
```

## 3. Agent Service (agent/v1/agent.proto)

```protobuf
syntax = "proto3";
package openclaw.agent.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/struct.proto";
import "common/v1/common.proto";

service AgentService {
  rpc CreateAgent(CreateAgentRequest) returns (Agent);
  rpc GetAgent(GetAgentRequest) returns (Agent);
  rpc ListAgents(ListAgentsRequest) returns (ListAgentsResponse);
  rpc UpdateAgent(UpdateAgentRequest) returns (Agent);
  rpc DeleteAgent(DeleteAgentRequest) returns (DeleteAgentResponse);

  // Lifecycle
  rpc StartAgent(StartAgentRequest) returns (AgentStatus);
  rpc StopAgent(StopAgentRequest) returns (AgentStatus);
  rpc RestartAgent(RestartAgentRequest) returns (AgentStatus);

  // Health
  rpc GetHealth(GetHealthRequest) returns (HealthResponse);
  rpc StreamHealth(StreamHealthRequest) returns (stream HealthResponse);
}

enum AgentState {
  AGENT_STATE_UNSPECIFIED = 0;
  AGENT_STATE_IDLE = 1;
  AGENT_STATE_RUNNING = 2;
  AGENT_STATE_ERROR = 3;
  AGENT_STATE_STOPPED = 4;
}

message Agent {
  string id = 1;
  string name = 2;
  string type = 3;           // "dev", "research", "reviewer", "architect"
  AgentState state = 4;
  google.protobuf.Struct config = 5;
  map<string, string> labels = 6;
  google.protobuf.Timestamp created_at = 7;
  google.protobuf.Timestamp updated_at = 8;
}

message CreateAgentRequest {
  string name = 1;
  string type = 2;
  google.protobuf.Struct config = 3;
  map<string, string> labels = 4;
}

message GetAgentRequest {
  string id = 1;
}

message ListAgentsRequest {
  openclaw.common.v1.Pagination pagination = 1;
  string type_filter = 2;
  AgentState state_filter = 3;
}

message ListAgentsResponse {
  repeated Agent agents = 1;
  openclaw.common.v1.PaginationResponse pagination = 2;
}

message UpdateAgentRequest {
  string id = 1;
  string name = 2;
  google.protobuf.Struct config = 3;
  map<string, string> labels = 4;
}

message DeleteAgentRequest {
  string id = 1;
}

message DeleteAgentResponse {
  bool success = 1;
}

message StartAgentRequest {
  string id = 1;
}

message StopAgentRequest {
  string id = 1;
  bool force = 2;
}

message RestartAgentRequest {
  string id = 1;
}

message AgentStatus {
  string agent_id = 1;
  AgentState state = 2;
  string message = 3;
  google.protobuf.Timestamp since = 4;
}

message GetHealthRequest {
  string agent_id = 1;
}

message StreamHealthRequest {
  string agent_id = 1;
  int32 interval_seconds = 2;
}

message HealthResponse {
  string agent_id = 1;
  bool healthy = 2;
  map<string, string> checks = 3;
  google.protobuf.Timestamp checked_at = 4;
}
```

## 4. Task Service (task/v1/task.proto)

```protobuf
syntax = "proto3";
package openclaw.task.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/struct.proto";
import "common/v1/common.proto";

service TaskService {
  rpc CreateTask(CreateTaskRequest) returns (Task);
  rpc GetTask(GetTaskRequest) returns (Task);
  rpc ListTasks(ListTasksRequest) returns (ListTasksResponse);
  rpc UpdateTaskStatus(UpdateTaskStatusRequest) returns (Task);
  rpc CancelTask(CancelTaskRequest) returns (Task);

  // Streaming
  rpc StreamTaskUpdates(StreamTaskRequest) returns (stream TaskUpdate);

  // Dependencies
  rpc AddDependency(AddDependencyRequest) returns (AddDependencyResponse);
  rpc GetReadyTasks(GetReadyTasksRequest) returns (ListTasksResponse);
}

enum TaskStatus {
  TASK_STATUS_UNSPECIFIED = 0;
  TASK_STATUS_PENDING = 1;
  TASK_STATUS_QUEUED = 2;
  TASK_STATUS_RUNNING = 3;
  TASK_STATUS_COMPLETED = 4;
  TASK_STATUS_FAILED = 5;
  TASK_STATUS_CANCELLED = 6;
}

enum TaskPriority {
  TASK_PRIORITY_LOW = 0;
  TASK_PRIORITY_NORMAL = 5;
  TASK_PRIORITY_HIGH = 8;
  TASK_PRIORITY_CRITICAL = 10;
}

message Task {
  string id = 1;
  string agent_id = 2;
  string type = 3;
  TaskStatus status = 4;
  TaskPriority priority = 5;
  google.protobuf.Struct input = 6;
  google.protobuf.Struct output = 7;
  string parent_task_id = 8;
  repeated string dependency_ids = 9;
  int32 retry_count = 10;
  int32 max_retries = 11;
  google.protobuf.Timestamp created_at = 12;
  google.protobuf.Timestamp started_at = 13;
  google.protobuf.Timestamp completed_at = 14;
  google.protobuf.Timestamp deadline = 15;
}

message CreateTaskRequest {
  string agent_id = 1;
  string type = 2;
  TaskPriority priority = 3;
  google.protobuf.Struct input = 4;
  string parent_task_id = 5;
  repeated string dependency_ids = 6;
  int32 max_retries = 7;
  google.protobuf.Timestamp deadline = 8;
}

message GetTaskRequest {
  string id = 1;
}

message ListTasksRequest {
  openclaw.common.v1.Pagination pagination = 1;
  string agent_id = 2;
  TaskStatus status_filter = 3;
  TaskPriority min_priority = 4;
}

message ListTasksResponse {
  repeated Task tasks = 1;
  openclaw.common.v1.PaginationResponse pagination = 2;
}

message UpdateTaskStatusRequest {
  string id = 1;
  TaskStatus status = 2;
  google.protobuf.Struct output = 3;
  string error_message = 4;
}

message CancelTaskRequest {
  string id = 1;
  string reason = 2;
}

message StreamTaskRequest {
  string task_id = 1;
}

message TaskUpdate {
  string task_id = 1;
  TaskStatus status = 2;
  string message = 3;
  float progress = 4; // 0.0 - 1.0
  google.protobuf.Timestamp timestamp = 5;
}

message AddDependencyRequest {
  string task_id = 1;
  string depends_on_task_id = 2;
}

message AddDependencyResponse {
  bool success = 1;
}

message GetReadyTasksRequest {
  string agent_id = 1;
  int32 limit = 2;
}
```

## 5. Memory Service (memory/v1/memory.proto)

```protobuf
syntax = "proto3";
package openclaw.memory.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/struct.proto";
import "google/protobuf/duration.proto";

service MemoryService {
  rpc Set(SetMemoryRequest) returns (Memory);
  rpc Get(GetMemoryRequest) returns (Memory);
  rpc Delete(DeleteMemoryRequest) returns (DeleteMemoryResponse);
  rpc List(ListMemoryRequest) returns (ListMemoryResponse);
  rpc Search(SearchMemoryRequest) returns (SearchMemoryResponse);
  rpc Clear(ClearMemoryRequest) returns (ClearMemoryResponse);
}

enum MemoryScope {
  MEMORY_SCOPE_PRIVATE = 0;
  MEMORY_SCOPE_SHARED = 1;
}

message Memory {
  string id = 1;
  string agent_id = 2;
  string key = 3;
  google.protobuf.Struct value = 4;
  MemoryScope scope = 5;
  google.protobuf.Duration ttl = 6;
  google.protobuf.Timestamp created_at = 7;
  google.protobuf.Timestamp updated_at = 8;
  google.protobuf.Timestamp expires_at = 9;
}

message SetMemoryRequest {
  string agent_id = 1;
  string key = 2;
  google.protobuf.Struct value = 3;
  MemoryScope scope = 4;
  google.protobuf.Duration ttl = 5;
}

message GetMemoryRequest {
  string agent_id = 1;
  string key = 2;
}

message DeleteMemoryRequest {
  string agent_id = 1;
  string key = 2;
}

message DeleteMemoryResponse {
  bool success = 1;
}

message ListMemoryRequest {
  string agent_id = 1;
  MemoryScope scope = 2;
  string key_prefix = 3;
  int32 limit = 4;
}

message ListMemoryResponse {
  repeated Memory memories = 1;
}

message SearchMemoryRequest {
  string agent_id = 1;
  string query = 2;
  MemoryScope scope = 3;
  int32 limit = 4;
}

message SearchMemoryResponse {
  repeated MemoryResult results = 1;
}

message MemoryResult {
  Memory memory = 1;
  float score = 2; // relevance score
}

message ClearMemoryRequest {
  string agent_id = 1;
  MemoryScope scope = 2;
}

message ClearMemoryResponse {
  int32 deleted_count = 1;
}
```

## 6. Communication Service (comm/v1/comm.proto)

```protobuf
syntax = "proto3";
package openclaw.comm.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/struct.proto";

service CommunicationService {
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse);
  rpc Subscribe(SubscribeRequest) returns (stream Message);
  rpc Broadcast(BroadcastRequest) returns (BroadcastResponse);
  rpc GetHistory(GetHistoryRequest) returns (GetHistoryResponse);
  rpc AcknowledgeMessage(AckMessageRequest) returns (AckMessageResponse);
}

enum MessageStatus {
  MESSAGE_STATUS_SENT = 0;
  MESSAGE_STATUS_DELIVERED = 1;
  MESSAGE_STATUS_READ = 2;
  MESSAGE_STATUS_FAILED = 3;
}

message Message {
  string id = 1;
  string from_agent_id = 2;
  string to_agent_id = 3;
  string topic = 4;
  google.protobuf.Struct payload = 5;
  MessageStatus status = 6;
  string correlation_id = 7; // for request-reply pattern
  google.protobuf.Timestamp created_at = 8;
}

message SendMessageRequest {
  string from_agent_id = 1;
  string to_agent_id = 2;
  string topic = 3;
  google.protobuf.Struct payload = 4;
  string correlation_id = 5;
  bool wait_for_reply = 6;
  int32 timeout_seconds = 7;
}

message SendMessageResponse {
  string message_id = 1;
  Message reply = 2; // populated if wait_for_reply=true
}

message SubscribeRequest {
  string agent_id = 1;
  repeated string topics = 2;
}

message BroadcastRequest {
  string from_agent_id = 1;
  string topic = 2;
  google.protobuf.Struct payload = 3;
}

message BroadcastResponse {
  int32 recipients = 1;
}

message GetHistoryRequest {
  string agent_id = 1;
  string topic = 2;
  int32 limit = 3;
  google.protobuf.Timestamp since = 4;
}

message GetHistoryResponse {
  repeated Message messages = 1;
}

message AckMessageRequest {
  string message_id = 1;
  string agent_id = 2;
}

message AckMessageResponse {
  bool success = 1;
}
```

## 7. LLM Service (llm/v1/llm.proto)

```protobuf
syntax = "proto3";
package openclaw.llm.v1;

import "google/protobuf/struct.proto";

service LLMService {
  rpc Complete(CompleteRequest) returns (CompleteResponse);
  rpc StreamComplete(CompleteRequest) returns (stream CompleteChunk);
  rpc ListProviders(ListProvidersRequest) returns (ListProvidersResponse);
  rpc ListModels(ListModelsRequest) returns (ListModelsResponse);
  rpc GetUsage(GetUsageRequest) returns (UsageResponse);
}

enum Role {
  ROLE_SYSTEM = 0;
  ROLE_USER = 1;
  ROLE_ASSISTANT = 2;
}

message ChatMessage {
  Role role = 1;
  string content = 2;
}

message CompleteRequest {
  string provider = 1;      // "anthropic", "openai", "ollama"
  string model = 2;         // "claude-sonnet-4-6", "gpt-4o", etc.
  repeated ChatMessage messages = 3;
  float temperature = 4;
  int32 max_tokens = 5;
  repeated string stop = 6;
  google.protobuf.Struct metadata = 7; // agent_id, task_id for tracking
}

message CompleteResponse {
  string id = 1;
  string content = 2;
  string model = 3;
  UsageInfo usage = 4;
  string finish_reason = 5;
}

message CompleteChunk {
  string id = 1;
  string delta = 2;
  string finish_reason = 3;
  UsageInfo usage = 4; // only in last chunk
}

message UsageInfo {
  int32 prompt_tokens = 1;
  int32 completion_tokens = 2;
  int32 total_tokens = 3;
  float cost_usd = 4;
}

message ListProvidersRequest {}

message ListProvidersResponse {
  repeated Provider providers = 1;
}

message Provider {
  string name = 1;
  bool available = 2;
  repeated string models = 3;
}

message ListModelsRequest {
  string provider = 1;
}

message ListModelsResponse {
  repeated Model models = 1;
}

message Model {
  string id = 1;
  string provider = 2;
  int32 max_tokens = 3;
  float input_cost_per_1k = 4;
  float output_cost_per_1k = 5;
}

message GetUsageRequest {
  string agent_id = 1;
  string period = 2; // "day", "week", "month"
}

message UsageResponse {
  int32 total_requests = 1;
  int32 total_tokens = 2;
  float total_cost_usd = 3;
  map<string, int32> by_model = 4;
}
```

---

_Proto files sẽ được generate Go code bằng `protoc` + `protoc-gen-go-grpc`._
_Xem SYSTEM_ARCHITECTURE.md cho context tổng thể._
