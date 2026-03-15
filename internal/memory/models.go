package memory

import "time"

// MemoryEntry represents a single key-value record stored for an agent.
type MemoryEntry struct {
	ID        string            `json:"id"`
	AgentID   string            `json:"agent_id"`
	Namespace string            `json:"namespace"`
	Key       string            `json:"key"`
	Value     string            `json:"value"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	ExpiresAt *time.Time        `json:"expires_at,omitempty"`
}

// IsExpired reports whether the entry has passed its TTL.
func (e *MemoryEntry) IsExpired() bool {
	if e.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*e.ExpiresAt)
}

// StoreRequest is the JSON payload for storing a memory entry.
type StoreRequest struct {
	AgentID   string            `json:"agent_id"`
	Namespace string            `json:"namespace"`
	Key       string            `json:"key"`
	Value     string            `json:"value"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	TTL       int               `json:"ttl_seconds,omitempty"` // seconds; 0 means no expiry
}

// SearchRequest is the JSON payload for searching memory entries.
type SearchRequest struct {
	AgentID   string `json:"agent_id"`
	Namespace string `json:"namespace"`
	Prefix    string `json:"prefix"`
}

// MemoryResponse wraps a single memory entry for JSON API responses.
type MemoryResponse struct {
	Entry *MemoryEntry `json:"entry"`
}

// MemoryListResponse wraps a list of memory entries for JSON API responses.
type MemoryListResponse struct {
	Entries []*MemoryEntry `json:"entries"`
	Count   int            `json:"count"`
}

// ErrorResponse represents a JSON error payload.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
