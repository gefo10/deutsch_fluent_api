package domain

import "time"

// CorrectionSeverity represents how serious a language error is.
type CorrectionSeverity string

const (
	// CorrectionSeverityMinor represents a small stylistic or preference issue.
	CorrectionSeverityMinor CorrectionSeverity = "minor"
	// CorrectionSeverityMajor represents a clear grammatical or vocabulary error.
	CorrectionSeverityMajor CorrectionSeverity = "major"
	// CorrectionSeverityCritical represents a fundamental error that changes meaning.
	CorrectionSeverityCritical CorrectionSeverity = "critical"
)

// ValidCorrectionSeverities contains all valid correction severity values.
var ValidCorrectionSeverities = map[CorrectionSeverity]bool{
	CorrectionSeverityMinor:    true,
	CorrectionSeverityMajor:    true,
	CorrectionSeverityCritical: true,
}

// GrammarCategory represents a specific area of German grammar.
type GrammarCategory string

const (
	// GrammarCategoryKonjunktivII represents Konjunktiv II (subjunctive) errors.
	GrammarCategoryKonjunktivII GrammarCategory = "konjunktiv_ii"
	// GrammarCategoryGenitive represents genitive case errors.
	GrammarCategoryGenitive GrammarCategory = "genitive"
	// GrammarCategoryWordOrder represents word order (Satzstellung) errors.
	GrammarCategoryWordOrder GrammarCategory = "word_order"
	// GrammarCategoryArticles represents article (der/die/das) errors.
	GrammarCategoryArticles GrammarCategory = "articles"
	// GrammarCategoryPrepositions represents preposition usage errors.
	GrammarCategoryPrepositions GrammarCategory = "prepositions"
	// GrammarCategoryOther represents other grammar errors.
	GrammarCategoryOther GrammarCategory = "other"
)

// Correction represents an inline grammar or vocabulary correction attached
// to a specific message in a conversation.
type Correction struct {
	ID              string             `json:"id"`
	MessageID       string             `json:"message_id"`
	ConversationID  string             `json:"conversation_id"`
	UserID          string             `json:"user_id"`
	OriginalText    string             `json:"original_text"`
	CorrectedText   string             `json:"corrected_text"`
	ExplanationDE   string             `json:"explanation_de"`
	ExplanationEN   string             `json:"explanation_en"`
	Severity        CorrectionSeverity `json:"severity"`
	GrammarCategory *GrammarCategory   `json:"grammar_category"`
	CreatedAt       time.Time          `json:"created_at"`
}
