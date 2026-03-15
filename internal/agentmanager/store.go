package agentmanager

import (
	"fmt"
	"sync"
	"time"
)

// AgentStore defines the persistence interface for agent records.
//
// TODO: Implement a PostgreSQL-backed store (e.g. PgAgentStore) using
// database/sql or pgx to replace MemoryAgentStore in production.
type AgentStore interface {
	Create(agent *Agent) error
	GetByID(id string) (*Agent, error)
	List(filterStatus, filterType string) ([]*Agent, error)
	Update(agent *Agent) error
	Delete(id string) error
	UpdateStatus(id string, status AgentStatus) error
	UpdateHeartbeat(id string, t time.Time) error
}

// MemoryAgentStore is an in-memory implementation of AgentStore backed by a
// map protected with a read-write mutex. Suitable for development and testing.
type MemoryAgentStore struct {
	mu     sync.RWMutex
	agents map[string]*Agent
}

// NewMemoryAgentStore creates an empty in-memory store.
func NewMemoryAgentStore() *MemoryAgentStore {
	return &MemoryAgentStore{
		agents: make(map[string]*Agent),
	}
}

func (s *MemoryAgentStore) Create(agent *Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.agents[agent.ID]; exists {
		return fmt.Errorf("agent with id %q already exists", agent.ID)
	}
	// Store a copy to prevent external mutation.
	stored := *agent
	s.agents[agent.ID] = &stored
	return nil
}

func (s *MemoryAgentStore) GetByID(id string) (*Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	agent, ok := s.agents[id]
	if !ok {
		return nil, fmt.Errorf("agent %q not found", id)
	}
	copy := *agent
	return &copy, nil
}

func (s *MemoryAgentStore) List(filterStatus, filterType string) ([]*Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Agent, 0, len(s.agents))
	for _, agent := range s.agents {
		if filterStatus != "" && string(agent.Status) != filterStatus {
			continue
		}
		if filterType != "" && string(agent.Type) != filterType {
			continue
		}
		copy := *agent
		result = append(result, &copy)
	}
	return result, nil
}

func (s *MemoryAgentStore) Update(agent *Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.agents[agent.ID]; !exists {
		return fmt.Errorf("agent %q not found", agent.ID)
	}
	stored := *agent
	s.agents[agent.ID] = &stored
	return nil
}

func (s *MemoryAgentStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.agents[id]; !exists {
		return fmt.Errorf("agent %q not found", id)
	}
	delete(s.agents, id)
	return nil
}

func (s *MemoryAgentStore) UpdateStatus(id string, status AgentStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	agent, exists := s.agents[id]
	if !exists {
		return fmt.Errorf("agent %q not found", id)
	}
	agent.Status = status
	agent.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *MemoryAgentStore) UpdateHeartbeat(id string, t time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	agent, exists := s.agents[id]
	if !exists {
		return fmt.Errorf("agent %q not found", id)
	}
	agent.LastHeartbeat = t
	agent.UpdatedAt = t
	return nil
}
