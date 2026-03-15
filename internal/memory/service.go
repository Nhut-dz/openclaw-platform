// Package memory contains the core logic for the Memory service.
//
// It provides persistent key-value storage with namespacing and prefix-based
// search. Entries support optional TTL-based expiration.
package memory

import (
	"crypto/rand"
	"fmt"
	"time"
)

// MemoryService is the business-logic layer that sits between HTTP handlers
// and the underlying MemoryStore.
type MemoryService struct {
	store MemoryStore
}

// NewMemoryService creates a service backed by the given store.
func NewMemoryService(store MemoryStore) *MemoryService {
	return &MemoryService{store: store}
}

// Store creates or updates a memory entry. If ttl is zero the entry never
// expires. Returns the persisted entry.
func (s *MemoryService) Store(agentID, namespace, key, value string, metadata map[string]string, ttl time.Duration) (*MemoryEntry, error) {
	if agentID == "" {
		return nil, fmt.Errorf("agent_id is required")
	}
	if namespace == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if key == "" {
		return nil, fmt.Errorf("key is required")
	}

	now := time.Now().UTC()

	// Check if entry already exists so we can preserve its ID and creation time.
	existing, _ := s.store.Get(agentID, namespace, key)

	entry := &MemoryEntry{
		AgentID:   agentID,
		Namespace: namespace,
		Key:       key,
		Value:     value,
		Metadata:  metadata,
		UpdatedAt: now,
	}

	if existing != nil {
		entry.ID = existing.ID
		entry.CreatedAt = existing.CreatedAt
	} else {
		entry.ID = generateID()
		entry.CreatedAt = now
	}

	if ttl > 0 {
		exp := now.Add(ttl)
		entry.ExpiresAt = &exp
	}

	if err := s.store.Set(entry); err != nil {
		return nil, fmt.Errorf("failed to store entry: %w", err)
	}
	return entry, nil
}

// Get retrieves a memory entry. Returns an error if not found.
func (s *MemoryService) Get(agentID, namespace, key string) (*MemoryEntry, error) {
	entry, err := s.store.Get(agentID, namespace, key)
	if err != nil {
		return nil, err
	}
	if entry == nil {
		return nil, fmt.Errorf("entry not found")
	}
	return entry, nil
}

// Delete removes a memory entry by composite key.
func (s *MemoryService) Delete(agentID, namespace, key string) error {
	return s.store.Delete(agentID, namespace, key)
}

// ListByAgent returns all non-expired entries belonging to the given agent.
func (s *MemoryService) ListByAgent(agentID string) ([]*MemoryEntry, error) {
	return s.store.ListByAgent(agentID)
}

// Search returns entries matching a key prefix within an agent/namespace scope.
func (s *MemoryService) Search(agentID, namespace, prefix string) ([]*MemoryEntry, error) {
	return s.store.Search(agentID, namespace, prefix)
}

// generateID produces a random hex ID (16 bytes = 32 hex chars).
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
