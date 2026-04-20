package domain

import "time"

// ConversationStatus represents the current state of a conversation session.
type ConversationStatus string

const (
	// ConversationStatusActive indicates an ongoing conversation.
	ConversationStatusActive ConversationStatus = "active"
	// ConversationStatusCompleted indicates a finished conversation.
	ConversationStatusCompleted ConversationStatus = "completed"
	// ConversationStatusAbandoned indicates a conversation the user left without completing.
	ConversationStatusAbandoned ConversationStatus = "abandoned"
)

// MessageRole represents who sent a message in a conversation.
type MessageRole string

const (
	// MessageRoleUser indicates a message sent by the human user.
	MessageRoleUser MessageRole = "user"
	// MessageRoleAssistant indicates a message sent by the AI tutor.
	MessageRoleAssistant MessageRole = "assistant"
)

// ValidMessageRoles contains all valid message role values.
var ValidMessageRoles = map[MessageRole]bool{
	MessageRoleUser:      true,
	MessageRoleAssistant: true,
}

// Conversation represents a back-and-forth dialogue session between a user
// and the AI tutor.
type Conversation struct {
	ID               string             `json:"id"`
	UserID           string             `json:"user_id"`
	TopicID          *string            `json:"topic_id"`
	Status           ConversationStatus `json:"status"`
	ProficiencyScore *float64           `json:"proficiency_score"`
	Summary          *string            `json:"summary"`
	StartedAt        time.Time          `json:"started_at"`
	EndedAt          *time.Time         `json:"ended_at"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

// Message represents a single message within a conversation.
type Message struct {
	ID             string      `json:"id"`
	ConversationID string      `json:"conversation_id"`
	Role           MessageRole `json:"role"`
	Content        string      `json:"content"`
	TokenCount     *int        `json:"token_count"`
	SequenceNumber int         `json:"sequence_number"`
	CreatedAt      time.Time   `json:"created_at"`
}
