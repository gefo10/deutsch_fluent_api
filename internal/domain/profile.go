package domain

import "time"

// UserProfile tracks a user's proficiency scores and learning patterns
// across their German conversation practice sessions.
type UserProfile struct {
	ID                 string            `json:"id"`
	UserID             string            `json:"user_id"`
	GrammarScore       float64           `json:"grammar_score"`
	VocabularyScore    float64           `json:"vocabulary_score"`
	FluencyScore       float64           `json:"fluency_score"`
	WeakSpots          []GrammarCategory `json:"weak_spots"`
	Preferences        map[string]string `json:"preferences"`
	TotalConversations int               `json:"total_conversations"`
	TotalCorrections   int               `json:"total_corrections"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}

// UserStreak tracks a user's daily practice consistency including current
// and longest streaks.
type UserStreak struct {
	ID               string     `json:"id"`
	UserID           string     `json:"user_id"`
	CurrentStreak    int        `json:"current_streak"`
	LongestStreak    int        `json:"longest_streak"`
	LastActivityDate *time.Time `json:"last_activity_date"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
