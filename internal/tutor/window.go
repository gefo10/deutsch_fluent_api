package tutor

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// buildCorrectionPrompt builds the user-facing prompt for correction extraction,
// including a short slice of recent conversation context.
func buildCorrectionPrompt(userMessage string, history []domain.Message) string {
	start := 0
	if len(history) > 6 {
		start = len(history) - 6
	}
	var lines []string
	for _, m := range history[start:] {
		lines = append(lines, fmt.Sprintf("[%s]: %s", m.Role, m.Content))
	}
	ctx := strings.Join(lines, "\n")
	return fmt.Sprintf("Recent conversation context:\n%s\n\nAnalyze this message for German language errors:\n\"%s\"", ctx, userMessage)
}

// applyTokenBudget trims the oldest messages from history when the estimated
// token count of history + newMessage exceeds maxTokenBudget.
// The first user message is always preserved for context.
// Returns a (possibly shorter) copy of history.
func applyTokenBudget(history []domain.Message, newMessage string) []domain.Message {
	totalTokens := estimateTokens(newMessage)
	for _, m := range history {
		totalTokens += estimateTokens(m.Content)
	}

	if totalTokens <= maxTokenBudget || len(history) <= 1 {
		return history
	}

	slog.Warn("trimming conversation history to fit token budget",
		slog.Int("total_estimated_tokens", totalTokens),
		slog.Int("budget", maxTokenBudget),
		slog.Int("message_count", len(history)),
	)

	keepFirst := history[0].Role == domain.MessageRoleUser

	trimmed := totalTokens
	removeFrom := 0
	if keepFirst {
		removeFrom = 1
	}

	removeUntil := removeFrom
	for removeUntil < len(history) && trimmed > maxTokenBudget {
		trimmed -= estimateTokens(history[removeUntil].Content)
		removeUntil++
	}

	var kept []domain.Message
	if keepFirst {
		kept = append(kept, history[0])
	}
	if removeUntil < len(history) {
		kept = append(kept, history[removeUntil:]...)
	}
	return kept
}
