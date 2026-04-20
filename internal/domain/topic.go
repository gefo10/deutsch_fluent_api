package domain

import "time"

// TopicCategory represents the thematic category of a conversation topic.
type TopicCategory string

const (
	// TopicCategoryPolitics represents political discussion topics.
	TopicCategoryPolitics TopicCategory = "politics"
	// TopicCategoryCulture represents cultural discussion topics.
	TopicCategoryCulture TopicCategory = "culture"
	// TopicCategoryDailyLife represents everyday life discussion topics.
	TopicCategoryDailyLife TopicCategory = "daily_life"
	// TopicCategoryProfessional represents professional/workplace discussion topics.
	TopicCategoryProfessional TopicCategory = "professional"
	// TopicCategoryAcademic represents academic discussion topics.
	TopicCategoryAcademic TopicCategory = "academic"
)

// ValidTopicCategories contains all valid topic category values.
var ValidTopicCategories = map[TopicCategory]bool{
	TopicCategoryPolitics:     true,
	TopicCategoryCulture:      true,
	TopicCategoryDailyLife:    true,
	TopicCategoryProfessional: true,
	TopicCategoryAcademic:     true,
}

// TopicDifficulty represents the CEFR difficulty level of a topic.
type TopicDifficulty string

const (
	// TopicDifficultyB2 represents upper-intermediate level.
	TopicDifficultyB2 TopicDifficulty = "b2"
	// TopicDifficultyC1 represents advanced level.
	TopicDifficultyC1 TopicDifficulty = "c1"
	// TopicDifficultyC2 represents proficiency level.
	TopicDifficultyC2 TopicDifficulty = "c2"
)

// ValidTopicDifficulties contains all valid topic difficulty values.
var ValidTopicDifficulties = map[TopicDifficulty]bool{
	TopicDifficultyB2: true,
	TopicDifficultyC1: true,
	TopicDifficultyC2: true,
}

// Topic represents a conversation starter or scenario with metadata used to
// guide German practice sessions.
type Topic struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	Category       TopicCategory   `json:"category"`
	Difficulty     TopicDifficulty `json:"difficulty"`
	ExamplePrompts []string        `json:"example_prompts"`
	IsActive       bool            `json:"is_active"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
