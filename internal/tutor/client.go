// Package tutor provides the AI tutor integration layer for conversation generation
// and grammar correction extraction. Supports Anthropic Claude and Google Gemini backends.
package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// maxTokenBudget is the approximate token budget for conversation history.
// Messages are trimmed when the estimated token count exceeds this threshold.
const maxTokenBudget = 6000

// Client wraps the Anthropic SDK and provides methods for the German tutor use case.
type Client struct {
	sdk       *anthropic.Client
	model     string
	maxTokens int
	logger    *slog.Logger
}

// NewClient creates a new tutor Client configured with the given API key, model, and max tokens.
// Returns an error if the API key is empty.
func NewClient(apiKey, model string, maxTokens int, logger *slog.Logger) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("anthropic API key is required")
	}
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	sdk := anthropic.NewClient(option.WithAPIKey(apiKey))

	return &Client{
		sdk:       &sdk,
		model:     model,
		maxTokens: maxTokens,
		logger:    logger,
	}, nil
}

// TutorRequest holds the inputs needed to generate a tutor response.
type TutorRequest struct {
	UserProfile         *domain.UserProfile
	Topic               *domain.Topic
	ConversationHistory []domain.Message
	NewUserMessage      string
}

// TutorResponse holds the result of a tutor message generation call.
type TutorResponse struct {
	Content      string
	InputTokens  int
	OutputTokens int
}

// StreamDelta is a single chunk of text emitted while streaming an assistant reply.
type StreamDelta struct {
	Content string
}

// StreamEmitter is called by streaming clients for each text chunk.
// Returning a non-nil error aborts the stream (used for client disconnect).
type StreamEmitter func(StreamDelta) error

// SendMessage sends the full conversation history to Claude and returns the assistant reply.
// It builds the system prompt from the user profile, injects the conversation history,
// and returns the raw assistant message content plus token usage.
func (c *Client) SendMessage(ctx context.Context, req TutorRequest) (TutorResponse, error) {
	systemPrompt := BuildSystemPrompt(req.UserProfile, req.Topic)

	messages := c.buildMessages(req.ConversationHistory, req.NewUserMessage)

	c.logger.DebugContext(ctx, "sending message to tutor",
		slog.Int("history_messages", len(req.ConversationHistory)),
		slog.Int("api_messages", len(messages)),
		slog.String("model", c.model),
	)

	resp, err := c.sdk.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: int64(c.maxTokens),
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: messages,
	})
	if err != nil {
		return TutorResponse{}, fmt.Errorf("anthropic API call failed: %w", err)
	}

	content := extractTextContent(resp)

	c.logger.InfoContext(ctx, "tutor response received",
		slog.Int64("input_tokens", resp.Usage.InputTokens),
		slog.Int64("output_tokens", resp.Usage.OutputTokens),
		slog.String("stop_reason", string(resp.StopReason)),
	)

	return TutorResponse{
		Content:      content,
		InputTokens:  int(resp.Usage.InputTokens),
		OutputTokens: int(resp.Usage.OutputTokens),
	}, nil
}

// StreamMessage streams the assistant reply token-by-token, calling emit for each
// text chunk. Returns the final accumulated content and token usage when the stream
// completes. If emit returns an error, streaming aborts and the error is returned
// (used for client-disconnect handling).
func (c *Client) StreamMessage(ctx context.Context, req TutorRequest, emit StreamEmitter) (TutorResponse, error) {
	systemPrompt := BuildSystemPrompt(req.UserProfile, req.Topic)
	messages := c.buildMessages(req.ConversationHistory, req.NewUserMessage)

	c.logger.DebugContext(ctx, "starting streaming tutor message",
		slog.Int("history_messages", len(req.ConversationHistory)),
		slog.String("model", c.model),
	)

	stream := c.sdk.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: int64(c.maxTokens),
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: messages,
	})

	var (
		contentBuilder strings.Builder
		inputTokens    int
		outputTokens   int
	)

	for stream.Next() {
		event := stream.Current()
		switch v := event.AsAny().(type) {
		case anthropic.MessageStartEvent:
			inputTokens = int(v.Message.Usage.InputTokens)
		case anthropic.ContentBlockDeltaEvent:
			delta := v.Delta
			if delta.Type == "text_delta" {
				text := delta.AsTextDelta().Text
				if text == "" {
					continue
				}
				contentBuilder.WriteString(text)
				if err := emit(StreamDelta{Content: text}); err != nil {
					_ = stream.Close()
					return TutorResponse{
						Content:      contentBuilder.String(),
						InputTokens:  inputTokens,
						OutputTokens: outputTokens,
					}, err
				}
			}
		case anthropic.MessageDeltaEvent:
			outputTokens = int(v.Usage.OutputTokens)
		}
	}

	if err := stream.Err(); err != nil {
		return TutorResponse{
			Content:      contentBuilder.String(),
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
		}, fmt.Errorf("anthropic stream failed: %w", err)
	}

	c.logger.InfoContext(ctx, "streaming tutor response completed",
		slog.Int("input_tokens", inputTokens),
		slog.Int("output_tokens", outputTokens),
	)

	return TutorResponse{
		Content:      contentBuilder.String(),
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
	}, nil
}

// buildMessages converts domain messages into Anthropic API message params,
// applying the shared token-budget sliding window before conversion.
func (c *Client) buildMessages(history []domain.Message, newUserMessage string) []anthropic.MessageParam {
	trimmed := applyTokenBudget(history, newUserMessage)

	messages := make([]anthropic.MessageParam, 0, len(trimmed)+1)
	for _, m := range trimmed {
		messages = append(messages, domainMsgToParam(m))
	}
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(newUserMessage)))
	return messages
}

// domainMsgToParam converts a domain.Message to an anthropic.MessageParam.
func domainMsgToParam(m domain.Message) anthropic.MessageParam {
	block := anthropic.NewTextBlock(m.Content)
	switch m.Role {
	case domain.MessageRoleAssistant:
		return anthropic.NewAssistantMessage(block)
	default:
		return anthropic.NewUserMessage(block)
	}
}

// extractTextContent concatenates all text content blocks from an Anthropic response.
func extractTextContent(resp *anthropic.Message) string {
	var parts []string
	for _, block := range resp.Content {
		if block.Type == "text" {
			parts = append(parts, block.AsText().Text)
		}
	}
	return strings.Join(parts, "")
}

// estimateTokens provides a rough token count estimate (1 token ~ 4 characters).
func estimateTokens(text string) int {
	n := len(text) / 4
	if n == 0 && len(text) > 0 {
		n = 1
	}
	return n
}

// BuildSystemPrompt constructs the German tutor system prompt personalized
// with the user's proficiency scores, known weak spots, and optional conversation topic.
func BuildSystemPrompt(profile *domain.UserProfile, topic *domain.Topic) string {
	grammarScore := 0.0
	vocabScore := 0.0
	fluencyScore := 0.0
	weakSpots := "none identified yet"

	if profile != nil {
		grammarScore = profile.GrammarScore
		vocabScore = profile.VocabularyScore
		fluencyScore = profile.FluencyScore

		if len(profile.WeakSpots) > 0 {
			spots := make([]string, len(profile.WeakSpots))
			for i, ws := range profile.WeakSpots {
				spots[i] = string(ws)
			}
			weakSpots = strings.Join(spots, ", ")
		}
	}

	prompt := fmt.Sprintf(`You are a German language tutor. You are helping an advanced German learner practice conversation.

The learner's current proficiency scores:
- Grammar: %.0f/100
- Vocabulary: %.0f/100
- Fluency: %.0f/100
- Known weak spots: %s

Your role:
- Respond naturally in German, matching C1/C2 register
- Keep your responses concise (2-4 sentences unless the topic demands more)
- Do NOT correct errors inline — corrections are handled separately by the corrections system
- Stay in character as a knowledgeable conversation partner, not a teacher
- If the learner writes in English, gently redirect them to German
- Adapt your vocabulary complexity to target slightly above their current level`,
		grammarScore, vocabScore, fluencyScore, weakSpots)

	if topic != nil {
		prompt += fmt.Sprintf("\n\nToday's conversation topic: \"%s\". %s", topic.Title, topic.Description)
	}

	return prompt
}

// ExtractedCorrection represents a single grammar or vocabulary correction
// extracted from a user's message by the AI.
type ExtractedCorrection struct {
	OriginalText    string                     `json:"original_text"`
	CorrectedText   string                     `json:"corrected_text"`
	ExplanationDE   string                     `json:"explanation_de"`
	ExplanationEN   string                     `json:"explanation_en"`
	Severity        domain.CorrectionSeverity  `json:"severity"`
	GrammarCategory *domain.GrammarCategory    `json:"grammar_category,omitempty"`
}

// GenerateSummary sends the conversation messages and corrections to Claude to produce
// a 2-3 sentence summary of the practice session. Uses the last 20 messages max to
// avoid token overload.
func (c *Client) GenerateSummary(ctx context.Context, messages []domain.Message, corrections []*domain.Correction) (string, error) {
	systemPrompt := "You are summarizing a German language practice session. In 2-3 sentences, describe: what topic was discussed, what the learner did well, and what grammar areas need more practice. Be encouraging and specific. Respond in English."

	// Use last 20 messages max.
	if len(messages) > 20 {
		messages = messages[len(messages)-20:]
	}

	var sb strings.Builder
	sb.WriteString("Conversation messages:\n")
	for _, m := range messages {
		sb.WriteString(fmt.Sprintf("[%s]: %s\n", m.Role, m.Content))
	}

	if len(corrections) > 0 {
		sb.WriteString("\nCorrections made during this session:\n")
		for _, corr := range corrections {
			sb.WriteString(fmt.Sprintf("- Original: %q -> Corrected: %q (Severity: %s", corr.OriginalText, corr.CorrectedText, corr.Severity))
			if corr.GrammarCategory != nil {
				sb.WriteString(fmt.Sprintf(", Category: %s", *corr.GrammarCategory))
			}
			sb.WriteString(")\n")
		}
	}

	resp, err := c.sdk.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 256,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(sb.String())),
		},
	})
	if err != nil {
		return "", fmt.Errorf("summary generation API call failed: %w", err)
	}

	content := extractTextContent(resp)

	c.logger.InfoContext(ctx, "conversation summary generated",
		slog.Int64("input_tokens", resp.Usage.InputTokens),
		slog.Int64("output_tokens", resp.Usage.OutputTokens),
	)

	return content, nil
}

// extractCorrectionsResult is the JSON structure returned by the tool-use call.
type extractCorrectionsResult struct {
	Corrections []ExtractedCorrection `json:"corrections"`
}

// ExtractCorrections analyzes a user message for grammar and vocabulary errors
// and returns structured corrections. Returns an empty slice if the message is error-free.
func (c *Client) ExtractCorrections(ctx context.Context, userMessage string, conversationContext []domain.Message) ([]ExtractedCorrection, error) {
	systemPrompt := `You are a German language error analysis tool. Analyze the user's German text for errors.
For each error found, use the extract_corrections tool to return structured data.
If the message is error-free, call the tool with an empty corrections array.

Categories of errors to identify:
- Grammar: wrong case, verb conjugation, word order, articles, prepositions, Konjunktiv
- Vocabulary: unnatural or incorrect word choices

Severity levels:
- minor: awkward but understood
- major: significantly impedes clarity
- critical: grammatically wrong

Grammar categories: konjunktiv_ii, genitive, word_order, articles, prepositions, other`

	userPrompt := buildCorrectionPrompt(userMessage, conversationContext)

	tool := anthropic.ToolParam{
		Name: "extract_corrections",
		Description: anthropic.String("Extract grammar and vocabulary corrections from a German text"),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"corrections": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"original_text": map[string]any{
								"type":        "string",
								"description": "The original incorrect text snippet",
							},
							"corrected_text": map[string]any{
								"type":        "string",
								"description": "The corrected version",
							},
							"explanation_de": map[string]any{
								"type":        "string",
								"description": "Brief explanation in German",
							},
							"explanation_en": map[string]any{
								"type":        "string",
								"description": "Brief explanation in English",
							},
							"severity": map[string]any{
								"type":        "string",
								"enum":        []string{"minor", "major", "critical"},
								"description": "Error severity level",
							},
							"grammar_category": map[string]any{
								"type":        "string",
								"enum":        []string{"konjunktiv_ii", "genitive", "word_order", "articles", "prepositions", "other"},
								"description": "Grammar category if applicable",
							},
						},
						"required": []string{"original_text", "corrected_text", "explanation_de", "explanation_en", "severity"},
					},
				},
			},
			Required: []string{"corrections"},
		},
	}

	c.logger.DebugContext(ctx, "extracting corrections",
		slog.String("user_message", userMessage),
		slog.Int("context_messages", len(conversationContext)),
	)

	resp, err := c.sdk.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: int64(c.maxTokens),
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt)),
		},
		Tools:      []anthropic.ToolUnionParam{{OfTool: &tool}},
		ToolChoice: anthropic.ToolChoiceParamOfTool("extract_corrections"),
	})
	if err != nil {
		return nil, fmt.Errorf("correction extraction API call failed: %w", err)
	}

	// Find the tool_use content block.
	for _, block := range resp.Content {
		if block.Type == "tool_use" {
			toolUse := block.AsToolUse()
			if toolUse.Name == "extract_corrections" {
				var result extractCorrectionsResult
				if err := json.Unmarshal(toolUse.Input, &result); err != nil {
					return nil, fmt.Errorf("failed to parse correction tool result: %w", err)
				}

				c.logger.InfoContext(ctx, "corrections extracted",
					slog.Int("correction_count", len(result.Corrections)),
				)

				return result.Corrections, nil
			}
		}
	}

	// No tool use block found — return empty corrections.
	c.logger.WarnContext(ctx, "no tool_use block in correction extraction response")
	return nil, nil
}
