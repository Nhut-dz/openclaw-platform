package agentmanager

import "time"

// AgentStatus represents the current operational state of an agent.
type AgentStatus string

const (
	AgentStatusIdle    AgentStatus = "idle"
	AgentStatusBusy    AgentStatus = "busy"
	AgentStatusOffline AgentStatus = "offline"
	AgentStatusError   AgentStatus = "error"
)

// ValidAgentStatus returns true if the given status is a recognized value.
func ValidAgentStatus(s string) bool {
	switch AgentStatus(s) {
	case AgentStatusIdle, AgentStatusBusy, AgentStatusOffline, AgentStatusError:
		return true
	}
	return false
}

// AgentType classifies the primary role of an agent.
type AgentType string

const (
	AgentTypeCoding     AgentType = "coding"
	AgentTypeResearch   AgentType = "research"
	AgentTypeAnalysis   AgentType = "analysis"
	AgentTypeAutomation AgentType = "automation"
)

// ValidAgentType returns true if the given type is a recognized value.
func ValidAgentType(t string) bool {
	switch AgentType(t) {
	case AgentTypeCoding, AgentTypeResearch, AgentTypeAnalysis, AgentTypeAutomation:
		return true
	}
	return false
}

// Agent represents a managed AI agent within the platform.
type Agent struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Type          AgentType         `json:"type"`
	Status        AgentStatus       `json:"status"`
	Config        map[string]string `json:"config,omitempty"`
	Capabilities  []string          `json:"capabilities,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
}

// CreateAgentRequest is the payload for registering a new agent.
type CreateAgentRequest struct {
	Name         string            `json:"name"`
	Type         string            `json:"type"`
	Config       map[string]string `json:"config,omitempty"`
	Capabilities []string          `json:"capabilities,omitempty"`
}

// UpdateAgentRequest is the payload for updating an existing agent.
type UpdateAgentRequest struct {
	Name         *string           `json:"name,omitempty"`
	Type         *string           `json:"type,omitempty"`
	Status       *string           `json:"status,omitempty"`
	Config       map[string]string `json:"config,omitempty"`
	Capabilities []string          `json:"capabilities,omitempty"`
}

// AgentResponse wraps an agent for JSON API responses.
type AgentResponse struct {
	Agent *Agent `json:"agent"`
}

// AgentListResponse wraps a list of agents for JSON API responses.
type AgentListResponse struct {
	Agents []*Agent `json:"agents"`
	Count  int      `json:"count"`
}

// ErrorResponse represents a JSON error payload.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
