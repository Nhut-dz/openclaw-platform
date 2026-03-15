package communication

import "time"

// ContentType classifies the format of a message payload.
type ContentType string

const (
	ContentTypeText ContentType = "text"
	ContentTypeJSON ContentType = "json"
)

// ValidContentType returns true if the given content type is recognized.
func ValidContentType(ct string) bool {
	switch ContentType(ct) {
	case ContentTypeText, ContentTypeJSON:
		return true
	}
	return false
}

// Priority represents the urgency level of a message.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

// ValidPriority returns true if the given priority is recognized.
func ValidPriority(p string) bool {
	switch Priority(p) {
	case PriorityLow, PriorityNormal, PriorityHigh:
		return true
	}
	return false
}

// Message represents a communication between agents, either direct or via a channel.
type Message struct {
	ID          string      `json:"id"`
	FromAgentID string      `json:"from_agent_id"`
	ToAgentID   string      `json:"to_agent_id,omitempty"`
	Channel     string      `json:"channel,omitempty"`
	Content     string      `json:"content"`
	ContentType ContentType `json:"content_type"`
	Priority    Priority    `json:"priority"`
	CreatedAt   time.Time   `json:"created_at"`
	ReadAt      *time.Time  `json:"read_at,omitempty"`
}

// Channel represents a pub/sub channel that agents can join to exchange messages.
type Channel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Members   []string  `json:"members"`
	CreatedAt time.Time `json:"created_at"`
}

// SendMessageRequest is the payload for sending a new message.
type SendMessageRequest struct {
	FromAgentID string `json:"from_agent_id"`
	ToAgentID   string `json:"to_agent_id,omitempty"`
	Channel     string `json:"channel,omitempty"`
	Content     string `json:"content"`
	ContentType string `json:"content_type"`
	Priority    string `json:"priority,omitempty"`
}

// ChannelCreateRequest is the payload for creating a new channel.
type ChannelCreateRequest struct {
	Name    string   `json:"name"`
	Members []string `json:"members,omitempty"`
}

// MessageResponse wraps a message for JSON API responses.
type MessageResponse struct {
	Message *Message `json:"message"`
}

// MessageListResponse wraps a list of messages for JSON API responses.
type MessageListResponse struct {
	Messages []*Message `json:"messages"`
	Count    int        `json:"count"`
}

// ChannelResponse wraps a channel for JSON API responses.
type ChannelResponse struct {
	Channel *Channel `json:"channel"`
}

// ChannelListResponse wraps a list of channels for JSON API responses.
type ChannelListResponse struct {
	Channels []*Channel `json:"channels"`
	Count    int        `json:"count"`
}

// ErrorResponse represents a JSON error payload.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
