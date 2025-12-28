package components

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
)

// QuestionCard renders a clickable question card for the dashboard.
func QuestionCard(q service.QuestionWithPrice) *h.Element {
	yesPct := int(q.YesPrice * 100)
	noPct := 100 - yesPct

	statusBadge := getStatusBadge(q.Status, "")
	deadlineText := formatDeadline(q.ResolutionDeadline)
	questionID := uuidToString(q.ID)

	return h.A(
		h.Href(fmt.Sprintf("/questions/%s", questionID)),
		h.Class("card bg-base-100 shadow-sm hover:shadow-md transition-shadow cursor-pointer block"),
		h.Div(
			h.Class("card-body"),
			// Header with title and status
			h.Div(
				h.Class("flex justify-between items-start gap-2 mb-2"),
				h.H2(
					h.Class("card-title text-lg line-clamp-2 flex-1"),
					h.Text(q.Title),
				),
				statusBadge,
			),
			// Description (truncated)
			h.If(
				q.Description.Valid && q.Description.String != "",
				h.P(
					h.Class("text-sm text-base-content/70 line-clamp-2 mb-4"),
					h.Text(q.Description.String),
				),
			),
			// Probability bar
			ProbabilityBar(yesPct),
			// Prices display
			h.Div(
				h.Class("flex justify-between mt-2 text-sm font-medium"),
				h.Span(
					h.Class("text-success"),
					h.Text(fmt.Sprintf("YES %d%%", yesPct)),
				),
				h.Span(
					h.Class("text-error"),
					h.Text(fmt.Sprintf("NO %d%%", noPct)),
				),
			),
			// Footer with metadata
			h.Div(
				h.Class("flex justify-between items-center mt-4 text-xs text-base-content/60"),
				h.Span(
					h.Text(fmt.Sprintf("by %s", q.CreatorName)),
				),
				h.If(
					deadlineText != "",
					h.Span(h.Text(deadlineText)),
				),
			),
		),
	)
}

// ResolvedQuestionCard renders a resolved question card.
func ResolvedQuestionCard(q service.ResolvedQuestionWithPrice) *h.Element {
	yesPct := int(q.YesPrice * 100)
	noPct := 100 - yesPct

	outcome := ""
	if q.ResolvedOutcome.Valid {
		outcome = q.ResolvedOutcome.String
	}
	statusBadge := getStatusBadge(q.Status, outcome)
	questionID := uuidToString(q.ID)

	resolvedText := ""
	if q.ResolvedAt.Valid {
		resolvedText = fmt.Sprintf("Resolved %s", q.ResolvedAt.Time.Format("Jan 2"))
	}

	return h.A(
		h.Href(fmt.Sprintf("/questions/%s", questionID)),
		h.Class("card bg-base-100 shadow-sm hover:shadow-md transition-shadow cursor-pointer block"),
		h.Div(
			h.Class("card-body"),
			// Header with title and status
			h.Div(
				h.Class("flex justify-between items-start gap-2 mb-2"),
				h.H2(
					h.Class("card-title text-lg line-clamp-2 flex-1"),
					h.Text(q.Title),
				),
				statusBadge,
			),
			// Description (truncated)
			h.If(
				q.Description.Valid && q.Description.String != "",
				h.P(
					h.Class("text-sm text-base-content/70 line-clamp-2 mb-4"),
					h.Text(q.Description.String),
				),
			),
			// Final probability bar
			ProbabilityBar(yesPct),
			// Final prices display
			h.Div(
				h.Class("flex justify-between mt-2 text-sm font-medium"),
				h.Span(
					h.Class("text-success"),
					h.Text(fmt.Sprintf("YES %d%%", yesPct)),
				),
				h.Span(
					h.Class("text-error"),
					h.Text(fmt.Sprintf("NO %d%%", noPct)),
				),
			),
			// Footer with metadata
			h.Div(
				h.Class("flex justify-between items-center mt-4 text-xs text-base-content/60"),
				h.Span(
					h.Text(fmt.Sprintf("by %s", q.CreatorName)),
				),
				h.If(
					resolvedText != "",
					h.Span(h.Text(resolvedText)),
				),
			),
		),
	)
}

// ProbabilityBar renders a horizontal bar showing YES/NO split.
func ProbabilityBar(yesPct int) *h.Element {
	return h.Div(
		h.Class("w-full bg-base-300 rounded-full h-2.5 flex overflow-hidden"),
		h.Div(
			h.Class("bg-success h-full"),
			h.Style(fmt.Sprintf("width: %d%%", yesPct)),
		),
		h.Div(
			h.Class("bg-error h-full"),
			h.Style(fmt.Sprintf("width: %d%%", 100-yesPct)),
		),
	)
}

// QuestionGrid renders a grid of live question cards.
func QuestionGrid(questions []service.QuestionWithPrice) *h.Element {
	cards := make([]h.Ren, len(questions))
	for i, q := range questions {
		cards[i] = QuestionCard(q)
	}

	return h.Div(
		h.Class("grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4"),
		h.Fragment(cards...),
	)
}

// ResolvedQuestionGrid renders a grid of resolved question cards.
func ResolvedQuestionGrid(questions []service.ResolvedQuestionWithPrice) *h.Element {
	cards := make([]h.Ren, len(questions))
	for i, q := range questions {
		cards[i] = ResolvedQuestionCard(q)
	}

	return h.Div(
		h.Class("grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4"),
		h.Fragment(cards...),
	)
}

// QuestionSection renders a section with title and grid for live questions.
func QuestionSection(title string, questions []service.QuestionWithPrice, emptyMessage string) *h.Element {
	return h.Div(
		h.Class("mb-8"),
		h.H2(
			h.Class("text-2xl font-bold mb-4"),
			h.Text(title),
		),
		h.If(
			len(questions) == 0,
			h.Div(
				h.Class("text-base-content/60 text-center py-8"),
				h.Text(emptyMessage),
			),
		),
		h.If(
			len(questions) > 0,
			QuestionGrid(questions),
		),
	)
}

// ResolvedQuestionSection renders a section with title and grid for resolved questions.
func ResolvedQuestionSection(title string, questions []service.ResolvedQuestionWithPrice, emptyMessage string) *h.Element {
	return h.Div(
		h.Class("mb-8"),
		h.H2(
			h.Class("text-2xl font-bold mb-4"),
			h.Text(title),
		),
		h.If(
			len(questions) == 0,
			h.Div(
				h.Class("text-base-content/60 text-center py-8"),
				h.Text(emptyMessage),
			),
		),
		h.If(
			len(questions) > 0,
			ResolvedQuestionGrid(questions),
		),
	)
}

// getStatusBadge returns the appropriate badge for a question status.
func getStatusBadge(status string, resolvedOutcome string) *h.Element {
	switch status {
	case "open":
		return BadgeSuccess("Open")
	case "closed":
		return BadgeWarning("Closed")
	case "resolved":
		if resolvedOutcome == "yes" {
			return BadgeInfo("YES")
		}
		return BadgeError("NO")
	default:
		return BadgeNeutral(status)
	}
}

// formatDeadline formats a timestamp for display.
func formatDeadline(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}

	now := time.Now()
	deadline := t.Time

	if deadline.Before(now) {
		return "Ended " + deadline.Format("Jan 2")
	}

	days := int(deadline.Sub(now).Hours() / 24)
	if days == 0 {
		return "Ends today"
	} else if days == 1 {
		return "Ends tomorrow"
	} else if days < 7 {
		return fmt.Sprintf("Ends in %d days", days)
	}
	return "Ends " + deadline.Format("Jan 2")
}

// uuidToString converts pgtype.UUID to string.
func uuidToString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	b := u.Bytes
	return fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		b[0], b[1], b[2], b[3],
		b[4], b[5],
		b[6], b[7],
		b[8], b[9],
		b[10], b[11], b[12], b[13], b[14], b[15])
}
