package domain

import "time"

// User represents a registered user of the Sprachfreund application.
type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	DisplayName    string    `json:"display_name"`
	NativeLanguage string    `json:"native_language"`
	ProfileScore   int       `json:"profile_score"`
	Role           string    `json:"role"`
	PasswordHash   string    `json:"-"` // never serialised to JSON
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
