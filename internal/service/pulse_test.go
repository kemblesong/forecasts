package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/repository"
)

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func TestFormatPromptDeadline(t *testing.T) {
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		deadline pgtype.Timestamptz
		want     string
	}{
		{"not set", pgtype.Timestamptz{}, "not set"},
		{"months away", timestamptz(time.Date(2027, 3, 31, 17, 0, 0, 0, time.UTC)), "Wednesday, March 31, 2027 17:00 UTC (97 days from now)"},
		{"one day", timestamptz(now.Add(30 * time.Hour)), "Friday, December 25, 2026 15:00 UTC (1 day from now)"},
		{"hours away", timestamptz(now.Add(2 * time.Hour)), "Thursday, December 24, 2026 11:00 UTC (less than 1 day from now)"},
		{"passed", timestamptz(now.Add(-time.Hour)), "Thursday, December 24, 2026 08:00 UTC (already passed)"},
		{"other time zone", timestamptz(time.Date(2027, 1, 1, 20, 0, 0, 0, time.FixedZone("EST", -5*60*60))), "Saturday, January 2, 2027 01:00 UTC (8 days from now)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatPromptDeadline(tt.deadline, now); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildUserPrompt(t *testing.T) {
	now := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	question := repository.Question{
		Title:              "Will Competitor X launch their SDK in Q1?",
		Description:        pgtype.Text{String: "Public release only.", Valid: true},
		ResolutionDeadline: timestamptz(time.Date(2027, 3, 31, 17, 0, 0, 0, time.UTC)),
	}
	search := &TavilyResponse{Results: []TavilySearchResult{{Title: "SDK preview", URL: "https://example.com/sdk", Content: "Preview is out."}}}
	previous := []repository.PulseUpdate{{
		Probability: float64ToNumeric(40),
		Reasoning:   "Earlier view.",
		CreatedAt:   timestamptz(time.Date(2026, 12, 23, 8, 30, 0, 0, time.UTC)),
	}}

	got := buildUserPrompt(question, search, previous, now)

	for _, want := range []string{
		"Today's date: Thursday, December 24, 2026",
		"Resolution deadline: Wednesday, March 31, 2027 17:00 UTC (97 days from now)",
		"Question: Will Competitor X launch their SDK in Q1?",
		"Public release only.",
		"https://example.com/sdk",
		"- Dec 23, 2026 08:30: 40% - Earlier view.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt is missing %q\n%s", want, got)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAnalyzeSendsConfiguredModelAndDates(t *testing.T) {
	var sent struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}

	s := NewPulseService(nil, "test-key", "test-model", "")
	s.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			return nil, err
		}
		body := `{"choices":[{"message":{"content":"{\"probability\": 62, \"reasoning\": \"Because.\"}"}}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})

	result, err := s.Analyze(context.Background(), repository.Question{
		Title:              "Will it ship?",
		ResolutionDeadline: timestamptz(time.Now().Add(72 * time.Hour)),
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	if sent.Model != "test-model" {
		t.Errorf("model = %q, want the configured model", sent.Model)
	}
	if len(sent.Messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(sent.Messages))
	}
	if user := sent.Messages[1].Content; !strings.Contains(user, "Today's date: ") || !strings.Contains(user, "days from now)") {
		t.Errorf("user message is missing the dates:\n%s", user)
	}
	if result.Probability != 62 {
		t.Errorf("probability = %v, want 62", result.Probability)
	}
}
