package tutor

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

func TestBuildSystemPrompt(t *testing.T) {
	tests := []struct {
		name            string
		profile         *domain.UserProfile
		topic           *domain.Topic
		wantContains    []string
		wantNotContains []string
	}{
		{
			name:    "nil profile and nil topic uses defaults",
			profile: nil,
			topic:   nil,
			wantContains: []string{
				"Grammar: 0/100",
				"Vocabulary: 0/100",
				"Fluency: 0/100",
				"none identified yet",
				"German language tutor",
			},
		},
		{
			name: "profile values injected",
			profile: &domain.UserProfile{
				GrammarScore:    85,
				VocabularyScore: 72,
				FluencyScore:    68,
				WeakSpots: []domain.GrammarCategory{
					domain.GrammarCategoryGenitive,
					domain.GrammarCategoryWordOrder,
				},
			},
			topic: nil,
			wantContains: []string{
				"Grammar: 85/100",
				"Vocabulary: 72/100",
				"Fluency: 68/100",
				"genitive, word_order",
			},
			wantNotContains: []string{
				"none identified yet",
			},
		},
		{
			name: "empty weak spots shows default",
			profile: &domain.UserProfile{
				GrammarScore:    50,
				VocabularyScore: 50,
				FluencyScore:    50,
				WeakSpots:       []domain.GrammarCategory{},
			},
			topic: nil,
			wantContains: []string{
				"Grammar: 50/100",
				"none identified yet",
			},
		},
		{
			name: "single weak spot",
			profile: &domain.UserProfile{
				WeakSpots: []domain.GrammarCategory{
					domain.GrammarCategoryArticles,
				},
			},
			topic: nil,
			wantContains: []string{
				"articles",
			},
			wantNotContains: []string{
				"none identified yet",
			},
		},
		{
			name:    "topic injected into prompt",
			profile: nil,
			topic: &domain.Topic{
				Title:       "Debating Climate Policy",
				Description: "Discuss Germany's Energiewende and trade-offs.",
			},
			wantContains: []string{
				`Today's conversation topic: "Debating Climate Policy"`,
				"Discuss Germany's Energiewende and trade-offs.",
			},
		},
		{
			name:    "nil topic does not add topic section",
			profile: nil,
			topic:   nil,
			wantNotContains: []string{
				"Today's conversation topic",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildSystemPrompt(tt.profile, tt.topic)

			for _, want := range tt.wantContains {
				assert.Contains(t, result, want, "expected prompt to contain %q", want)
			}
			for _, notWant := range tt.wantNotContains {
				assert.NotContains(t, result, notWant, "expected prompt to NOT contain %q", notWant)
			}
		})
	}
}

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "empty string", input: "", want: 0},
		{name: "short string", input: "Hi", want: 1},
		{name: "typical sentence", input: "Hallo, wie geht es Ihnen?", want: 6},
		{name: "longer text", input: "Das ist ein etwas laengerer Satz, der mehr Tokens haben sollte.", want: 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := estimateTokens(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}
