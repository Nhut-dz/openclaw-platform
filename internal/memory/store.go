package memory

import (
	"fmt"
	"strings"
	"sync"
)

// MemoryStore defines the persistence interface for memory entries.
type MemoryStore interface {
	// Set creates or updates a memory entry.
	Set(entry *MemoryEntry) error
	// Get retrieves a single entry by composite key. Returns nil if not found or expired.
	Get(agentID, namespace, key string) (*MemoryEntry, error)
	// Delete removes an entry by composite key.
	Delete(agentID, namespace, key string) error
	// ListByAgent returns all non-expired entries for the given agent.
	ListByAgent(agentID string) ([]*MemoryEntry, error)
	// ListByNamespace returns all non-expired entries for a given agent and namespace.
	ListByNamespace(agentID, namespace string) ([]*MemoryEntry, error)
	// Search returns non-expired entries whose key starts with prefix.
	Search(agentID, namespace, prefix string) ([]*MemoryEntry, error)
}

// compositeKey builds the internal map key from the three logical key parts.
func compositeKey(agentID, namespace, key string) string {
	return agentID + "\x00" + namespace + "\x00" + key
}

// MemoryMapStore is an in-memory implementation of MemoryStore backed by a map
// protected with a read-write mutex. Expired entries are lazily removed on read.
type MemoryMapStore struct {
	mu      sync.RWMutex
	entries map[string]*MemoryEntry // compositeKey -> entry
}

// NewMemoryMapStore creates a ready-to-use in-memory store.
func NewMemoryMapStore() *MemoryMapStore {
	return &MemoryMapStore{
		entries: make(map[string]*MemoryEntry),
	}
}

func (s *MemoryMapStore) Set(entry *MemoryEntry) error {
	if entry == nil {
		return fmt.Errorf("entry must not be nil")
	}
	ck := compositeKey(entry.AgentID, entry.Namespace, entry.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.entries[ck] = entry
	return nil
}

func (s *MemoryMapStore) Get(agentID, namespace, key string) (*MemoryEntry, error) {
	ck := compositeKey(agentID, namespace, key)

	s.mu.RLock()
	entry, ok := s.entries[ck]
	s.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	// Lazy expiration: if the entry is expired, delete it and return nil.
	if entry.IsExpired() {
		s.mu.Lock()
		delete(s.entries, ck)
		s.mu.Unlock()
		return nil, nil
	}

	return entry, nil
}

func (s *MemoryMapStore) Delete(agentID, namespace, key string) error {
	ck := compositeKey(agentID, namespace, key)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.entries[ck]; !ok {
		return fmt.Errorf("entry not found")
	}
	delete(s.entries, ck)
	return nil
}

func (s *MemoryMapStore) ListByAgent(agentID string) ([]*MemoryEntry, error) {
	prefix := agentID + "\x00"

	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*MemoryEntry
	for ck, entry := range s.entries {
		if strings.HasPrefix(ck, prefix) {
			if entry.IsExpired() {
				continue // skip expired; lazy cleanup happens on direct Get
			}
			result = append(result, entry)
		}
	}
	return result, nil
}

func (s *MemoryMapStore) ListByNamespace(agentID, namespace string) ([]*MemoryEntry, error) {
	prefix := agentID + "\x00" + namespace + "\x00"

	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*MemoryEntry
	for ck, entry := range s.entries {
		if strings.HasPrefix(ck, prefix) {
			if entry.IsExpired() {
				continue
			}
			result = append(result, entry)
		}
	}
	return result, nil
}

func (s *MemoryMapStore) Search(agentID, namespace, prefix string) ([]*MemoryEntry, error) {
	ckPrefix := agentID + "\x00" + namespace + "\x00" + prefix

	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*MemoryEntry
	for ck, entry := range s.entries {
		if strings.HasPrefix(ck, ckPrefix) {
			if entry.IsExpired() {
				continue
			}
			result = append(result, entry)
		}
	}
	return result, nil
}
