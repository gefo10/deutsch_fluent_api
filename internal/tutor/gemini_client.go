package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"google.golang.org/genai"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

// GeminiClient wraps the Google Gemini SDK and implements the same SendMessage /
// ExtractCorrections interface as the Anthropic Client.
type GeminiClient struct {
	client    *genai.Client
	model     string
	maxTokens int
	logger    *slog.Logger
}

// NewGeminiClient creates a new GeminiClient. Returns an error if apiKey is empty.
func NewGeminiClient(ctx context.Context, apiKey, model string, maxTokens int, logger *slog.Logger) (*GeminiClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("gemini API key is required")
	}
	if model == "" {
		model = "gemini-2.0-flash"
	}
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("creating gemini client: %w", err)
	}

	return &GeminiClient{
		client:    client,
		model:     model,
		maxTokens: maxTokens,
		logger:    logger,
	}, nil
}

// SendMessage sends the conversation history to Gemini and returns the assistant reply.
// It applies the shared token-budget sliding window before sending.
func (c *GeminiClient) SendMessage(ctx context.Context, req TutorRequest) (TutorResponse, error) {
	systemPrompt := BuildSystemPrompt(req.UserProfile, req.Topic)
	trimmed := applyTokenBudget(req.ConversationHistory, req.NewUserMessage)

	contents := make([]*genai.Content, 0, len(trimmed)+1)
	for _, msg := range trimmed {
		contents = append(contents, &genai.Content{
			Role:  geminiRole(msg.Role),
			Parts: []*genai.Part{{Text: msg.Content}},
		})
	}
	contents = append(contents, &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{{Text: req.NewUserMessage}},
	})

	maxOut := int32(c.maxTokens)
	result, err := c.client.Models.GenerateContent(ctx, c.model, contents, &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: systemPrompt}},
		},
		MaxOutputTokens: maxOut,
	})
	if err != nil {
		return TutorResponse{}, fmt.Errorf("gemini API call failed: %w", err)
	}

	content := geminiText(result)
	inputTokens, outputTokens := geminiUsage(result)

	c.logger.InfoContext(ctx, "gemini tutor response received",
		slog.Int("input_tokens", inputTokens),
		slog.Int("output_tokens", outputTokens),
		slog.String("model", c.model),
	)

	return TutorResponse{
		Content:      content,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
	}, nil
}

// StreamMessage streams the assistant reply chunk-by-chunk via Gemini's
// GenerateContentStream, invoking emit for each delta. Returns the final
// accumulated content and token usage when the stream completes.
func (c *GeminiClient) StreamMessage(ctx context.Context, req TutorRequest, emit StreamEmitter) (TutorResponse, error) {
	systemPrompt := BuildSystemPrompt(req.UserProfile, req.Topic)
	trimmed := applyTokenBudget(req.ConversationHistory, req.NewUserMessage)

	contents := make([]*genai.Content, 0, len(trimmed)+1)
	for _, msg := range trimmed {
		contents = append(contents, &genai.Content{
			Role:  geminiRole(msg.Role),
			Parts: []*genai.Part{{Text: msg.Content}},
		})
	}
	contents = append(contents, &genai.Content{
		Role:  "user",
		Parts: []*genai.Part{{Text: req.NewUserMessage}},
	})

	maxOut := int32(c.maxTokens)
	cfg := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPrompt}}},
		MaxOutputTokens:   maxOut,
	}

	var (
		contentBuilder strings.Builder
		inputTokens    int
		outputTokens   int
	)

	for chunk, err := range c.client.Models.GenerateContentStream(ctx, c.model, contents, cfg) {
		if err != nil {
			return TutorResponse{
				Content:      contentBuilder.String(),
				InputTokens:  inputTokens,
				OutputTokens: outputTokens,
			}, fmt.Errorf("gemini stream failed: %w", err)
		}
		if chunk == nil {
			continue
		}
		text := geminiText(chunk)
		if text != "" {
			contentBuilder.WriteString(text)
			if err := emit(StreamDelta{Content: text}); err != nil {
				return TutorResponse{
					Content:      contentBuilder.String(),
					InputTokens:  inputTokens,
					OutputTokens: outputTokens,
				}, err
			}
		}
		// Final chunk carries usage metadata.
		if in, out := geminiUsage(chunk); in > 0 || out > 0 {
			inputTokens, outputTokens = in, out
		}
	}

	c.logger.InfoContext(ctx, "gemini streaming tutor response completed",
		slog.Int("input_tokens", inputTokens),
		slog.Int("output_tokens", outputTokens),
	)

	return TutorResponse{
		Content:      contentBuilder.String(),
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
	}, nil
}

// ExtractCorrections uses Gemini function calling to extract structured grammar
// corrections from a user message. Returns an empty slice if none are found.
func (c *GeminiClient) ExtractCorrections(ctx context.Context, userMessage string, conversationContext []domain.Message) ([]ExtractedCorrection, error) {
	systemPrompt := `You are a German language error analysis tool. Analyze the user's German text for errors.
Use the record_corrections function to return structured data.
If the message is error-free, call the function with an empty corrections array.

Severity: minor=awkward but understood, major=significantly impedes clarity, critical=grammatically wrong.
Grammar categories: konjunktiv_ii, genitive, word_order, articles, prepositions, other.`

	userPrompt := buildCorrectionPrompt(userMessage, conversationContext)

	tool := &genai.Tool{
		FunctionDeclarations: []*genai.FunctionDeclaration{
			{
				Name:        "record_corrections",
				Description: "Record grammar and vocabulary corrections found in the German text",
				Parameters: &genai.Schema{
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"corrections": {
							Type: genai.TypeArray,
							Items: &genai.Schema{
								Type: genai.TypeObject,
								Properties: map[string]*genai.Schema{
									"original_text":    {Type: genai.TypeString, Description: "The original incorrect snippet"},
									"corrected_text":   {Type: genai.TypeString, Description: "The corrected version"},
									"explanation_de":   {Type: genai.TypeString, Description: "Brief explanation in German"},
									"explanation_en":   {Type: genai.TypeString, Description: "Brief explanation in English"},
									"severity":         {Type: genai.TypeString, Enum: []string{"minor", "major", "critical"}},
									"grammar_category": {Type: genai.TypeString, Enum: []string{"konjunktiv_ii", "genitive", "word_order", "articles", "prepositions", "other"}},
								},
								Required: []string{"original_text", "corrected_text", "explanation_de", "explanation_en", "severity"},
							},
						},
					},
					Required: []string{"corrections"},
				},
			},
		},
	}

	result, err := c.client.Models.GenerateContent(ctx, c.model,
		[]*genai.Content{
			{Role: "user", Parts: []*genai.Part{{Text: userPrompt}}},
		},
		&genai.GenerateContentConfig{
			SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPrompt}}},
			Tools:             []*genai.Tool{tool},
			ToolConfig: &genai.ToolConfig{
				FunctionCallingConfig: &genai.FunctionCallingConfig{
					Mode:                 genai.FunctionCallingConfigModeAny,
					AllowedFunctionNames: []string{"record_corrections"},
				},
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("gemini correction extraction failed: %w", err)
	}

	if len(result.Candidates) == 0 || result.Candidates[0].Content == nil {
		c.logger.WarnContext(ctx, "no candidates in gemini correction response")
		return nil, nil
	}

	for _, part := range result.Candidates[0].Content.Parts {
		if part.FunctionCall != nil && part.FunctionCall.Name == "record_corrections" {
			raw, err := json.Marshal(part.FunctionCall.Args)
			if err != nil {
				return nil, fmt.Errorf("marshalling gemini function args: %w", err)
			}
			var res extractCorrectionsResult
			if err := json.Unmarshal(raw, &res); err != nil {
				return nil, fmt.Errorf("parsing gemini correction result: %w", err)
			}
			c.logger.InfoContext(ctx, "gemini corrections extracted",
				slog.Int("correction_count", len(res.Corrections)),
			)
			return res.Corrections, nil
		}
	}

	c.logger.WarnContext(ctx, "no function_call in gemini correction response")
	return nil, nil
}

// GenerateSummary sends the conversation messages and corrections to Gemini to produce
// a 2-3 sentence summary of the practice session. Uses the last 20 messages max to
// avoid token overload.
func (c *GeminiClient) GenerateSummary(ctx context.Context, messages []domain.Message, corrections []*domain.Correction) (string, error) {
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

	result, err := c.client.Models.GenerateContent(ctx, c.model,
		[]*genai.Content{
			{Role: "user", Parts: []*genai.Part{{Text: sb.String()}}},
		},
		&genai.GenerateContentConfig{
			SystemInstruction: &genai.Content{Parts: []*genai.Part{{Text: systemPrompt}}},
			MaxOutputTokens:   256,
		},
	)
	if err != nil {
		return "", fmt.Errorf("gemini summary generation failed: %w", err)
	}

	content := geminiText(result)

	c.logger.InfoContext(ctx, "gemini conversation summary generated",
		slog.String("model", c.model),
	)

	return content, nil
}

// geminiRole maps a domain MessageRole to the Gemini content role string.
func geminiRole(role domain.MessageRole) string {
	if role == domain.MessageRoleAssistant {
		return "model"
	}
	return "user"
}

// geminiText extracts the first text part from a Gemini response.
func geminiText(result *genai.GenerateContentResponse) string {
	if len(result.Candidates) == 0 || result.Candidates[0].Content == nil {
		return ""
	}
	for _, p := range result.Candidates[0].Content.Parts {
		if p.Text != "" {
			return p.Text
		}
	}
	return ""
}

// geminiUsage extracts token counts from a Gemini response.
func geminiUsage(result *genai.GenerateContentResponse) (input, output int) {
	if result.UsageMetadata == nil {
		return 0, 0
	}
	return int(result.UsageMetadata.PromptTokenCount), int(result.UsageMetadata.CandidatesTokenCount)
}
