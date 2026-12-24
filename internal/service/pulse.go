package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrMissingAPIKey = errors.New("missing API key")
	ErrAPIError      = errors.New("API request failed")
)

type PulseService struct {
	queries     *repository.Queries
	httpClient  *http.Client
	openaiKey   string
	openaiModel string
	tavilyKey   string
}

func NewPulseService(q *repository.Queries, openaiKey, openaiModel, tavilyKey string) *PulseService {
	return &PulseService{
		queries: q,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		openaiKey:   openaiKey,
		openaiModel: openaiModel,
		tavilyKey:   tavilyKey,
	}
}

// TavilySearchResult represents a single result from Tavily search
type TavilySearchResult struct {
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

// TavilyResponse represents the response from Tavily search API
type TavilyResponse struct {
	Results []TavilySearchResult `json:"results"`
	Answer  string               `json:"answer,omitempty"`
}

// PulseResult represents the result of analyzing a question
type PulseResult struct {
	Probability float64  `json:"probability"`
	Reasoning   string   `json:"reasoning"`
	Sources     []string `json:"sources"`
}

// Search calls Tavily API to search for information related to a query
func (s *PulseService) Search(ctx context.Context, query string) (*TavilyResponse, error) {
	if s.tavilyKey == "" {
		return nil, ErrMissingAPIKey
	}

	payload := map[string]interface{}{
		"api_key":             s.tavilyKey,
		"query":               query,
		"search_depth":        "advanced",
		"include_answer":      true,
		"include_raw_content": false,
		"max_results":         5,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.tavily.com/search", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrAPIError, resp.StatusCode, string(respBody))
	}

	var result TavilyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// buildUserPrompt assembles the question, its dates, and the evidence for the model.
// now is passed in so the model always knows the current date, whatever its training cutoff.
func buildUserPrompt(question repository.Question, searchResults *TavilyResponse, previousUpdates []repository.PulseUpdate, now time.Time) string {
	// Build context from search results
	var searchContext strings.Builder
	if searchResults != nil && len(searchResults.Results) > 0 {
		searchContext.WriteString("Recent search results:\n\n")
		for i, result := range searchResults.Results {
			searchContext.WriteString(fmt.Sprintf("%d. %s\n   %s\n   %s\n\n", i+1, result.Title, result.URL, result.Content))
		}
		if searchResults.Answer != "" {
			searchContext.WriteString(fmt.Sprintf("Summary: %s\n\n", searchResults.Answer))
		}
	}

	// Build context from previous updates
	var previousContext strings.Builder
	if len(previousUpdates) > 0 {
		previousContext.WriteString("Previous analysis updates:\n\n")
		for _, update := range previousUpdates {
			prob := numericToFloat64(update.Probability)
			previousContext.WriteString(fmt.Sprintf("- %s: %.0f%% - %s\n",
				update.CreatedAt.Time.UTC().Format("Jan 2, 2006 15:04"),
				prob,
				update.Reasoning))
		}
		previousContext.WriteString("\n")
	}

	// Get description text
	description := ""
	if question.Description.Valid {
		description = question.Description.String
	}

	return fmt.Sprintf(`Today's date: %s
Resolution deadline: %s

Question: %s

Description/Resolution Criteria: %s

%s%s

Based on all available information, estimate the probability that this question resolves YES by the resolution deadline.`,
		now.UTC().Format("Monday, January 2, 2006"),
		formatPromptDeadline(question.ResolutionDeadline, now),
		question.Title,
		description,
		searchContext.String(),
		previousContext.String(),
	)
}

// formatPromptDeadline describes the deadline and how far away it is, so the model
// doesn't have to work out the time remaining.
func formatPromptDeadline(deadline pgtype.Timestamptz, now time.Time) string {
	if !deadline.Valid {
		return "not set"
	}

	date := deadline.Time.UTC().Format("Monday, January 2, 2006 15:04 MST")
	remaining := deadline.Time.Sub(now)
	days := int(remaining.Hours() / 24)

	switch {
	case remaining <= 0:
		return date + " (already passed)"
	case days == 0:
		return date + " (less than 1 day from now)"
	case days == 1:
		return date + " (1 day from now)"
	default:
		return fmt.Sprintf("%s (%d days from now)", date, days)
	}
}

// Analyze calls OpenAI to analyze search results and produce a probability estimate
func (s *PulseService) Analyze(ctx context.Context, question repository.Question, searchResults *TavilyResponse, previousUpdates []repository.PulseUpdate) (*PulseResult, error) {
	if s.openaiKey == "" {
		return nil, ErrMissingAPIKey
	}

	systemPrompt := `You are an expert forecaster analyzing information to estimate the probability of future events.
Your task is to analyze the given question and available information to produce:
1. A probability estimate (0-100) for the YES outcome
2. A concise 2-3 sentence reasoning explaining your estimate

Be calibrated: if evidence is mixed or unclear, probabilities should reflect uncertainty (closer to 50%).
If you have strong evidence pointing one direction, adjust the probability accordingly.
Use today's date and the resolution deadline to judge how much time is left for the event to happen.

Respond with valid JSON in this exact format:
{"probability": <number 0-100>, "reasoning": "<2-3 sentence explanation>"}`

	userPrompt := buildUserPrompt(question, searchResults, previousUpdates, time.Now())

	payload := map[string]interface{}{
		"model": s.openaiModel,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"max_completion_tokens": 2000,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.openaiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status %d: %s", ErrAPIError, resp.StatusCode, string(respBody))
	}

	var openaiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&openaiResp); err != nil {
		return nil, fmt.Errorf("failed to decode OpenAI response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	// Parse the JSON from the response
	content := openaiResp.Choices[0].Message.Content

	// Clean up the response - remove markdown code blocks if present
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var result PulseResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAI response as JSON: %w (content: %s)", err, content)
	}

	// Clamp probability to 0-100
	if result.Probability < 0 {
		result.Probability = 0
	}
	if result.Probability > 100 {
		result.Probability = 100
	}

	// Extract sources from search results
	if searchResults != nil {
		for _, r := range searchResults.Results {
			result.Sources = append(result.Sources, r.URL)
		}
	}

	return &result, nil
}

// ProcessQuestion performs a complete pulse update for a question
func (s *PulseService) ProcessQuestion(ctx context.Context, question repository.Question) error {
	log.Printf("Processing pulse question: %s", question.Title)

	// 1. Search for relevant information
	searchResults, err := s.Search(ctx, question.Title)
	if err != nil {
		log.Printf("Search failed for question %s: %v", question.ID.Bytes, err)
		// Continue without search results - we can still analyze with just the question
		searchResults = nil
	}

	// 2. Get previous updates for context
	previousUpdates, err := s.queries.ListPulseUpdatesByQuestion(ctx, repository.ListPulseUpdatesByQuestionParams{
		QuestionID: question.ID,
		Limit:      5,
	})
	if err != nil {
		log.Printf("Failed to get previous updates: %v", err)
		previousUpdates = nil
	}

	// 3. Analyze and get probability
	result, err := s.Analyze(ctx, question, searchResults, previousUpdates)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	log.Printf("Analysis result for %s: %.0f%% - %s", question.Title, result.Probability, result.Reasoning)

	// 4. Store the pulse update
	_, err = s.queries.CreatePulseUpdate(ctx, repository.CreatePulseUpdateParams{
		QuestionID:  question.ID,
		Probability: float64ToNumeric(result.Probability),
		Reasoning:   result.Reasoning,
		Sources:     result.Sources,
	})
	if err != nil {
		return fmt.Errorf("failed to create pulse update: %w", err)
	}

	// 5. Update the question's current probability
	_, err = s.queries.UpdateQuestionProbability(ctx, repository.UpdateQuestionProbabilityParams{
		ID:                 question.ID,
		CurrentProbability: float64ToNumeric(result.Probability),
	})
	if err != nil {
		return fmt.Errorf("failed to update question probability: %w", err)
	}

	return nil
}

// float64ToNumeric converts a float64 to pgtype.Numeric
func float64ToNumeric(f float64) pgtype.Numeric {
	// Use big.Float for precise conversion
	bf := big.NewFloat(f)
	// Scale to 8 decimal places
	bf.Mul(bf, big.NewFloat(100000000))
	bi, _ := bf.Int(nil)

	return pgtype.Numeric{
		Int:   bi,
		Exp:   -8,
		Valid: true,
	}
}
