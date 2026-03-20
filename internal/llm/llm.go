package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aetherseal/mimic/internal/config"
)

const (
	defaultTimeout = 30 * time.Second
)

type Extractor struct {
	client  *http.Client
	baseURL string
	model   string
	apiKey  string
	cfg     *config.Config
}

type Metadata struct {
	Tags       []string `json:"tags"`
	Category   string   `json:"category"`
	Importance int      `json:"importance"`
	Summary    string   `json:"summary"`
}

type openAIRequest struct {
	Model          string         `json:"model"`
	Messages       []message      `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
	Temperature    float64        `json:"temperature"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type openAIResponse struct {
	Choices []choice `json:"choices"`
}

type choice struct {
	Message message `json:"message"`
}

func NewExtractor(ctx context.Context, cfg *config.Config) (*Extractor, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api key is required (set COFFER_API_KEY)")
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.groq.com/openai/v1"
	}

	if cfg.Model == "" {
		cfg.Model = "llama-3.2-3b-instruct"
	}

	return &Extractor{
		client: &http.Client{
			Timeout: defaultTimeout,
		},
		baseURL: strings.TrimSuffix(cfg.BaseURL, "/"),
		model:   cfg.Model,
		apiKey:  cfg.APIKey,
		cfg:     cfg,
	}, nil
}

func (e *Extractor) ExtractMetadata(ctx context.Context, content string, forceCategory string) (*Metadata, error) {
	req, err := e.buildRequest(content, forceCategory)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/chat/completions", bytes.NewReader(req))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var openAIResp openAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openAIResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from LLM")
	}

	rawJSON := openAIResp.Choices[0].Message.Content

	var meta Metadata
	if err := json.Unmarshal([]byte(rawJSON), &meta); err != nil {
		return e.parseWithDefaults(rawJSON, err)
	}

	if forceCategory != "" {
		meta.Category = forceCategory
	}

	return &meta, nil
}

func (e *Extractor) buildRequest(content string, forceCategory string) ([]byte, error) {
	categories := e.cfg.Categories
	if forceCategory != "" {
		categories = []string{forceCategory}
	}

	categoriesStr := fmt.Sprintf("%v", categories)

	exampleJSON := fmt.Sprintf(`{
  "tags": ["api", "rest", "authentication"],
  "category": "Architecture",
  "importance": 7,
  "summary": "Implemented JWT authentication for REST API endpoints"
}`)

	systemPrompt := fmt.Sprintf(`You are a metadata extractor for code memories.

Return ONLY valid JSON with this exact structure:

Example:
%s

Rules:
- tags: return %d to %d lowercase keywords (single words, no phrases)
- category: one of %s
- importance: integer 1-10 (1-3: minor/trivial, 4-7: standard work, 8-10: critical/core decisions)
- summary: one sentence describing what this code or context is about
- Return ONLY the JSON, no explanation, no markdown, no text before or after`, exampleJSON, e.cfg.MinTags, e.cfg.MaxTags, categoriesStr)

	userPrompt := fmt.Sprintf("Analyze the following content and extract metadata:\n\n%s", content)

	req := openAIRequest{
		Model:       e.model,
		Temperature: 0.3,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
	}

	return json.Marshal(req)
}

func (e *Extractor) parseWithDefaults(rawJSON string, parseErr error) (*Metadata, error) {
	defaultMeta := &Metadata{
		Tags:       []string{"uncategorized"},
		Category:   "Feature",
		Importance: 5,
		Summary:    "Metadata extraction failed - please review manually",
	}

	if rawJSON == "" {
		return defaultMeta, fmt.Errorf("empty response: %w", parseErr)
	}

	rawJSON = strings.TrimSpace(rawJSON)

	if strings.HasPrefix(rawJSON, "```") {
		lines := strings.SplitN(rawJSON, "\n", 3)
		if len(lines) >= 3 {
			rawJSON = strings.TrimSuffix(lines[2], "```")
			rawJSON = strings.TrimSpace(rawJSON)
		}
	}

	if err := json.Unmarshal([]byte(rawJSON), defaultMeta); err != nil {
		return defaultMeta, fmt.Errorf("failed to parse LLM JSON (using defaults): %w. Raw: %s", parseErr, rawJSON)
	}

	return defaultMeta, nil
}

func (e *Extractor) Close() error {
	return nil
}

type ExtractedItem struct {
	Content   string
	Decision  bool
	Reasoning string
}

func (e *Extractor) ExtractDecisions(ctx context.Context, activityLog string) ([]ExtractedItem, error) {
	req, err := e.buildDecisionRequest(activityLog)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/chat/completions", bytes.NewReader(req))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var openAIResp openAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openAIResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from LLM")
	}

	rawJSON := openAIResp.Choices[0].Message.Content
	var decisions []ExtractedItem
	if err := json.Unmarshal([]byte(rawJSON), &decisions); err != nil {
		return nil, fmt.Errorf("failed to parse decisions: %w. Raw: %s", err, rawJSON)
	}

	return decisions, nil
}

func (e *Extractor) buildDecisionRequest(activityLog string) ([]byte, error) {
	systemPrompt := `You are an AI assistant analyzing code activity to extract key decisions.

Analyze the activity log and identify any DECISIONS, PATTERNS, or IMPORTANT FACTS made during this session.

Return a JSON array of objects. Each object should have:
- content: The key decision/pattern/fact (1-2 sentences)
- decision: true if this is a significant decision, false if just a note
- reasoning: Brief explanation of why this is important

Return ONLY the JSON array, no markdown, no explanation.

Example response:
[
  {"content": "Decided to use SQLite FTS5 for full-text search instead of external search", "decision": true, "reasoning": "Important architectural choice"},
  {"content": "Created migration function for database schema updates", "decision": false, "reasoning": "Implementation detail"}
]`

	userPrompt := fmt.Sprintf("Analyze this activity log and extract key decisions:\n\n%s", activityLog)

	req := openAIRequest{
		Model:       e.model,
		Temperature: 0.3,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
	}

	return json.Marshal(req)
}

func (e *Extractor) GenerateSessionSummary(ctx context.Context, recentActivity string) (*Metadata, error) {
	req, err := e.buildSummaryRequest(recentActivity)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/chat/completions", bytes.NewReader(req))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var openAIResp openAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(openAIResp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from LLM")
	}

	rawJSON := openAIResp.Choices[0].Message.Content
	var meta Metadata
	if err := json.Unmarshal([]byte(rawJSON), &meta); err != nil {
		meta = Metadata{
			Tags:       []string{"session", "summary", "auto"},
			Category:   "Session Summary",
			Importance: 6,
			Summary:    recentActivity[:min(len(recentActivity), 200)],
		}
		return &meta, nil
	}

	meta.Category = "Session Summary"
	return &meta, nil
}

func (e *Extractor) buildSummaryRequest(recentActivity string) ([]byte, error) {
	exampleJSON := fmt.Sprintf(`{
  "tags": ["session", "feature", "api"],
  "category": "Session Summary",
  "importance": 7,
  "summary": "Implemented user authentication with JWT tokens. Added login/logout endpoints and session management."
}`)

	systemPrompt := fmt.Sprintf(`You are a session summarizer for coding sessions.

Analyze the recent activity and create a concise summary of what was accomplished.

Return ONLY valid JSON with this exact structure:

Example:
%s

Rules:
- tags: return %d to %d lowercase keywords summarizing the session
- category: MUST be "Session Summary"
- importance: integer 1-10 (higher for more productive sessions)
- summary: 1-2 sentences summarizing what was done

Return ONLY the JSON, no explanation, no markdown.`, exampleJSON, e.cfg.MinTags, e.cfg.MaxTags)

	userPrompt := fmt.Sprintf("Summarize this coding session:\n\n%s", recentActivity)

	req := openAIRequest{
		Model:       e.model,
		Temperature: 0.3,
		Messages: []message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: responseFormat{Type: "json_object"},
	}

	return json.Marshal(req)
}
