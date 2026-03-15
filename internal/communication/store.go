package communication

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// MessageStore defines the persistence interface for message records.
type MessageStore interface {
	Save(msg *Message) error
	GetByID(id string) (*Message, error)
	ListByChannel(channel string, limit int) ([]*Message, error)
	ListByAgent(agentID string, limit int) ([]*Message, error)
	MarkRead(id string) error
}

// ChannelStore defines the persistence interface for channel records.
type ChannelStore interface {
	Create(ch *Channel) error
	GetByID(id string) (*Channel, error)
	GetByName(name string) (*Channel, error)
	List() ([]*Channel, error)
	AddMember(channelID, agentID string) error
	RemoveMember(channelID, agentID string) error
}

// MemoryMessageStore is an in-memory implementation of MessageStore.
type MemoryMessageStore struct {
	mu       sync.RWMutex
	messages map[string]*Message
}

// NewMemoryMessageStore creates an empty in-memory message store.
func NewMemoryMessageStore() *MemoryMessageStore {
	return &MemoryMessageStore{
		messages: make(map[string]*Message),
	}
}

func (s *MemoryMessageStore) Save(msg *Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.messages[msg.ID]; exists {
		return fmt.Errorf("message with id %q already exists", msg.ID)
	}
	stored := *msg
	s.messages[msg.ID] = &stored
	return nil
}

func (s *MemoryMessageStore) GetByID(id string) (*Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	msg, ok := s.messages[id]
	if !ok {
		return nil, fmt.Errorf("message %q not found", id)
	}
	cp := *msg
	return &cp, nil
}

func (s *MemoryMessageStore) ListByChannel(channel string, limit int) ([]*Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Message
	for _, msg := range s.messages {
		if msg.Channel == channel {
			cp := *msg
			result = append(result, &cp)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *MemoryMessageStore) ListByAgent(agentID string, limit int) ([]*Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Message
	for _, msg := range s.messages {
		if msg.FromAgentID == agentID || msg.ToAgentID == agentID {
			cp := *msg
			result = append(result, &cp)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *MemoryMessageStore) MarkRead(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg, ok := s.messages[id]
	if !ok {
		return fmt.Errorf("message %q not found", id)
	}
	now := time.Now().UTC()
	msg.ReadAt = &now
	return nil
}

// MemoryChannelStore is an in-memory implementation of ChannelStore.
type MemoryChannelStore struct {
	mu       sync.RWMutex
	channels map[string]*Channel
}

// NewMemoryChannelStore creates an empty in-memory channel store.
func NewMemoryChannelStore() *MemoryChannelStore {
	return &MemoryChannelStore{
		channels: make(map[string]*Channel),
	}
}

func (s *MemoryChannelStore) Create(ch *Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Enforce unique names.
	for _, existing := range s.channels {
		if existing.Name == ch.Name {
			return fmt.Errorf("channel with name %q already exists", ch.Name)
		}
	}

	if _, exists := s.channels[ch.ID]; exists {
		return fmt.Errorf("channel with id %q already exists", ch.ID)
	}

	stored := *ch
	stored.Members = make([]string, len(ch.Members))
	copy(stored.Members, ch.Members)
	s.channels[ch.ID] = &stored
	return nil
}

func (s *MemoryChannelStore) GetByID(id string) (*Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ch, ok := s.channels[id]
	if !ok {
		return nil, fmt.Errorf("channel %q not found", id)
	}
	return copyChannel(ch), nil
}

func (s *MemoryChannelStore) GetByName(name string) (*Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, ch := range s.channels {
		if ch.Name == name {
			return copyChannel(ch), nil
		}
	}
	return nil, fmt.Errorf("channel with name %q not found", name)
}

func (s *MemoryChannelStore) List() ([]*Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Channel, 0, len(s.channels))
	for _, ch := range s.channels {
		result = append(result, copyChannel(ch))
	}
	return result, nil
}

func (s *MemoryChannelStore) AddMember(channelID, agentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.channels[channelID]
	if !ok {
		return fmt.Errorf("channel %q not found", channelID)
	}

	for _, m := range ch.Members {
		if m == agentID {
			return fmt.Errorf("agent %q is already a member of channel %q", agentID, channelID)
		}
	}

	ch.Members = append(ch.Members, agentID)
	return nil
}

func (s *MemoryChannelStore) RemoveMember(channelID, agentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.channels[channelID]
	if !ok {
		return fmt.Errorf("channel %q not found", channelID)
	}

	for i, m := range ch.Members {
		if m == agentID {
			ch.Members = append(ch.Members[:i], ch.Members[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("agent %q is not a member of channel %q", agentID, channelID)
}

// copyChannel returns a deep copy of a Channel to prevent external mutation.
func copyChannel(ch *Channel) *Channel {
	cp := *ch
	cp.Members = make([]string, len(ch.Members))
	copy(cp.Members, ch.Members)
	return &cp
}
