// Package communication contains the core logic for the Communication service.
//
// It handles inter-agent message passing, pub/sub channel management,
// and broadcast notifications. Agents can send direct messages to each other
// or publish messages to named channels.
package communication

import (
	"crypto/rand"
	"fmt"
	"time"
)

// CommunicationService orchestrates messaging and channel operations.
type CommunicationService struct {
	messages MessageStore
	channels ChannelStore
}

// NewCommunicationService creates a service backed by the given stores.
func NewCommunicationService(messages MessageStore, channels ChannelStore) *CommunicationService {
	return &CommunicationService{
		messages: messages,
		channels: channels,
	}
}

// SendMessage validates and persists a new message. The message may target a
// specific agent (direct message) or a channel (broadcast). At least one of
// toAgentID or channel must be provided.
func (s *CommunicationService) SendMessage(from, to, channel, content, contentType string) (*Message, error) {
	if from == "" {
		return nil, fmt.Errorf("from_agent_id is required")
	}
	if to == "" && channel == "" {
		return nil, fmt.Errorf("either to_agent_id or channel is required")
	}
	if content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if contentType == "" {
		contentType = "text"
	}
	if !ValidContentType(contentType) {
		return nil, fmt.Errorf("invalid content_type %q: must be text or json", contentType)
	}

	// If targeting a channel, verify it exists.
	if channel != "" {
		if _, err := s.channels.GetByName(channel); err != nil {
			return nil, fmt.Errorf("channel %q not found", channel)
		}
	}

	msg := &Message{
		ID:          generateID(),
		FromAgentID: from,
		ToAgentID:   to,
		Channel:     channel,
		Content:     content,
		ContentType: ContentType(contentType),
		Priority:    PriorityNormal,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.messages.Save(msg); err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}
	return msg, nil
}

// SendMessageWithPriority is like SendMessage but allows specifying a priority.
func (s *CommunicationService) SendMessageWithPriority(from, to, channel, content, contentType, priority string) (*Message, error) {
	msg, err := s.SendMessage(from, to, channel, content, contentType)
	if err != nil {
		return nil, err
	}
	if priority != "" {
		if !ValidPriority(priority) {
			return nil, fmt.Errorf("invalid priority %q: must be low, normal, or high", priority)
		}
		msg.Priority = Priority(priority)
	}
	return msg, nil
}

// GetMessages retrieves messages filtered by agent ID and/or channel name.
// If both are empty, an error is returned. The limit caps the number of results.
func (s *CommunicationService) GetMessages(agentID string, channel string, limit int) ([]*Message, error) {
	if agentID == "" && channel == "" {
		return nil, fmt.Errorf("either agent id or channel is required")
	}
	if limit <= 0 {
		limit = 50
	}

	if channel != "" {
		return s.messages.ListByChannel(channel, limit)
	}
	return s.messages.ListByAgent(agentID, limit)
}

// CreateChannel creates a new named channel with optional initial members.
func (s *CommunicationService) CreateChannel(name string, members []string) (*Channel, error) {
	if name == "" {
		return nil, fmt.Errorf("channel name is required")
	}

	if members == nil {
		members = []string{}
	}

	ch := &Channel{
		ID:        generateID(),
		Name:      name,
		Members:   members,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.channels.Create(ch); err != nil {
		return nil, fmt.Errorf("failed to create channel: %w", err)
	}
	return ch, nil
}

// JoinChannel adds an agent to an existing channel.
func (s *CommunicationService) JoinChannel(channelID, agentID string) error {
	if channelID == "" {
		return fmt.Errorf("channel id is required")
	}
	if agentID == "" {
		return fmt.Errorf("agent id is required")
	}
	return s.channels.AddMember(channelID, agentID)
}

// LeaveChannel removes an agent from an existing channel.
func (s *CommunicationService) LeaveChannel(channelID, agentID string) error {
	if channelID == "" {
		return fmt.Errorf("channel id is required")
	}
	if agentID == "" {
		return fmt.Errorf("agent id is required")
	}
	return s.channels.RemoveMember(channelID, agentID)
}

// ListChannels returns all channels.
func (s *CommunicationService) ListChannels() ([]*Channel, error) {
	return s.channels.List()
}

// generateID produces a random hex string suitable for identifiers.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
