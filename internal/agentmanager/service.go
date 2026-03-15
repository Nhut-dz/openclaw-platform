// Package agentmanager contains the core logic for the Agent Manager service.
//
// It handles agent registration and deregistration, agent state machine
// (idle, busy, error, offline), capability registry, and agent health
// monitoring via heartbeats.
package agentmanager

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

// AgentManagerService orchestrates agent lifecycle operations.
type AgentManagerService struct {
	store AgentStore
}

// NewAgentManagerService creates a service backed by the given store.
func NewAgentManagerService(store AgentStore) *AgentManagerService {
	return &AgentManagerService{store: store}
}

// RegisterAgent validates the request, creates a new agent, and persists it.
func (s *AgentManagerService) RegisterAgent(req CreateAgentRequest) (*Agent, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("agent name is required")
	}
	if !ValidAgentType(req.Type) {
		return nil, fmt.Errorf("invalid agent type %q: must be one of coding, research, analysis, automation", req.Type)
	}

	now := time.Now().UTC()
	agent := &Agent{
		ID:            generateID(),
		Name:          req.Name,
		Type:          AgentType(req.Type),
		Status:        AgentStatusIdle,
		Config:        req.Config,
		Capabilities:  req.Capabilities,
		CreatedAt:     now,
		UpdatedAt:     now,
		LastHeartbeat: now,
	}

	if agent.Config == nil {
		agent.Config = make(map[string]string)
	}
	if agent.Capabilities == nil {
		agent.Capabilities = []string{}
	}

	if err := s.store.Create(agent); err != nil {
		return nil, fmt.Errorf("failed to register agent: %w", err)
	}
	return agent, nil
}

// GetAgent retrieves a single agent by ID.
func (s *AgentManagerService) GetAgent(id string) (*Agent, error) {
	if id == "" {
		return nil, fmt.Errorf("agent id is required")
	}
	agent, err := s.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	return agent, nil
}

// ListAgents returns agents optionally filtered by status and/or type.
func (s *AgentManagerService) ListAgents(filterStatus, filterType string) ([]*Agent, error) {
	if filterStatus != "" && !ValidAgentStatus(filterStatus) {
		return nil, fmt.Errorf("invalid status filter %q", filterStatus)
	}
	if filterType != "" && !ValidAgentType(filterType) {
		return nil, fmt.Errorf("invalid type filter %q", filterType)
	}
	return s.store.List(filterStatus, filterType)
}

// UpdateAgent applies partial updates to an existing agent.
func (s *AgentManagerService) UpdateAgent(id string, req UpdateAgentRequest) (*Agent, error) {
	agent, err := s.store.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		if *req.Name == "" {
			return nil, fmt.Errorf("agent name cannot be empty")
		}
		agent.Name = *req.Name
	}
	if req.Type != nil {
		if !ValidAgentType(*req.Type) {
			return nil, fmt.Errorf("invalid agent type %q", *req.Type)
		}
		agent.Type = AgentType(*req.Type)
	}
	if req.Status != nil {
		if !ValidAgentStatus(*req.Status) {
			return nil, fmt.Errorf("invalid agent status %q", *req.Status)
		}
		agent.Status = AgentStatus(*req.Status)
	}
	if req.Config != nil {
		agent.Config = req.Config
	}
	if req.Capabilities != nil {
		agent.Capabilities = req.Capabilities
	}

	agent.UpdatedAt = time.Now().UTC()

	if err := s.store.Update(agent); err != nil {
		return nil, fmt.Errorf("failed to update agent: %w", err)
	}
	return agent, nil
}

// DeleteAgent removes an agent by ID.
func (s *AgentManagerService) DeleteAgent(id string) error {
	if id == "" {
		return fmt.Errorf("agent id is required")
	}
	return s.store.Delete(id)
}

// Heartbeat records a heartbeat for the given agent, indicating it is alive.
func (s *AgentManagerService) Heartbeat(id string) error {
	if id == "" {
		return fmt.Errorf("agent id is required")
	}
	return s.store.UpdateHeartbeat(id, time.Now().UTC())
}

// GetAgentsByCapability returns all agents that advertise the given capability.
func (s *AgentManagerService) GetAgentsByCapability(capability string) ([]*Agent, error) {
	if capability == "" {
		return nil, fmt.Errorf("capability is required")
	}

	all, err := s.store.List("", "")
	if err != nil {
		return nil, err
	}

	target := strings.ToLower(capability)
	var matched []*Agent
	for _, agent := range all {
		for _, cap := range agent.Capabilities {
			if strings.ToLower(cap) == target {
				matched = append(matched, agent)
				break
			}
		}
	}
	return matched, nil
}

// generateID produces a random hex string suitable for agent identifiers.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
