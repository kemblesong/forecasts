package questions

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/pages"
	"github.com/kemblesong/forecasts/partials/trades"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

// View displays a question detail page with trading interface.
// Route: /questions/{id} (manually registered in main.go)
func View(ctx *h.RequestContext) *h.Page {
	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	questionService := htmgoservice.Get[service.QuestionService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		ctx.Redirect("/login", 302)
		return nil
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		ctx.Redirect("/login", 302)
		return nil
	}

	questionID := chi.URLParam(ctx.Request, "id")

	// Get question details
	question, err := questionService.GetQuestionByID(ctx.Request.Context(), parseUUID(questionID))
	if err != nil {
		return h.NewPage(
			pages.RootPage(
				pages.PageWithNavbar(user,
					h.Div(
						h.Class("container mx-auto p-4"),
						c.AlertError("Question not found"),
						h.A(
							h.Href("/"),
							h.Class("btn btn-ghost mt-4"),
							h.Text("Back to Dashboard"),
						),
					),
				),
			),
		)
	}

	// Calculate prices
	yesShares := numericToFloat64(question.YesShares)
	noShares := numericToFloat64(question.NoShares)
	b := numericToFloat64(question.LiquidityParam)
	yesPrice := service.CalculateYesPrice(yesShares, noShares, b)
	yesPct := int(yesPrice * 100)
	noPct := 100 - yesPct

	// Get user's position for this question
	queries := htmgoservice.Get[repository.Queries](locator)
	position, posErr := queries.GetPosition(ctx.Request.Context(), repository.GetPositionParams{
		UserID:     user.ID,
		QuestionID: question.ID,
	})
	hasPosition := posErr == nil && !errors.Is(posErr, pgx.ErrNoRows)

	// Get volume
	volume, _ := queries.GetTotalVolumeByQuestion(ctx.Request.Context(), question.ID)

	// Get trades for timeline
	allTrades, _ := queries.GetTradesByQuestion(ctx.Request.Context(), question.ID)

	return h.NewPage(
		pages.RootPage(
			pages.PageWithNavbar(user,
				h.Div(
					h.Class("container mx-auto p-4 max-w-4xl"),

					// Back link
					h.A(
						h.Href("/"),
						h.Class("btn btn-ghost btn-sm mb-4"),
						h.Text("< Back to Dashboard"),
					),

					// Question card
					h.Div(
						h.Class("card bg-base-100 shadow-lg"),
						h.Div(
							h.Class("card-body"),

							// Header with title and status
							h.Div(
								h.Class("flex justify-between items-start gap-4 mb-4"),
								h.H1(
									h.Class("text-2xl font-bold flex-1"),
									h.Text(question.Title),
								),
								getStatusBadge(question.Status, question.ResolvedOutcome),
							),

							// Description
							h.If(
								question.Description.Valid && question.Description.String != "",
								h.P(
									h.Class("text-base-content/70 mb-6"),
									h.Text(question.Description.String),
								),
							),

							// Large probability display
							h.Div(
								h.Class("mb-6"),
								c.ProbabilityBar(yesPct),
								h.Div(
									h.Class("flex justify-between mt-3 text-lg font-bold"),
									h.Span(
										h.Class("text-success"),
										h.TextF("YES %d%%", yesPct),
									),
									h.Span(
										h.Class("text-error"),
										h.TextF("NO %d%%", noPct),
									),
								),
							),

							// Trading buttons (only if open)
							h.If(
								question.Status == "open",
								tradingSection(questionID, user.CreditBalance),
							),

							// User's position (if any)
							h.If(hasPosition, positionCard(position)),

							// Trade timeline
							tradeTimeline(allTrades),

							// Metadata
							h.Div(
								h.Class("divider"),
							),
							h.Div(
								h.Class("flex flex-wrap gap-4 text-sm text-base-content/60"),
								h.Span(h.TextF("Volume: %.0f credits", numericToFloat64(volume))),
								h.If(
									question.ResolutionDeadline.Valid,
									h.Span(h.TextF("Deadline: %s", question.ResolutionDeadline.Time.Format("Jan 2, 2006 3:04 PM"))),
								),
							),
						),
					),

					// Modal container for HTMX
					h.Div(h.Id("buy-modal-container")),
				),
			),
		),
	)
}

func tradingSection(questionID string, balance int32) *h.Element {
	return h.Div(
		h.Class("flex gap-4 mb-6"),
		c.ButtonSuccess("Buy YES",
			c.WithSize("lg"),
			c.WithClass("flex-1"),
			c.WithAttrs(
				h.Attribute("hx-get", fmt.Sprintf("%s?question_id=%s&side=yes", h.GetPartialPath(trades.BuyModal), questionID)),
				h.Attribute("hx-target", "#buy-modal-container"),
				h.Attribute("hx-swap", "innerHTML"),
			),
		),
		c.ButtonError("Buy NO",
			c.WithSize("lg"),
			c.WithClass("flex-1"),
			c.WithAttrs(
				h.Attribute("hx-get", fmt.Sprintf("%s?question_id=%s&side=no", h.GetPartialPath(trades.BuyModal), questionID)),
				h.Attribute("hx-target", "#buy-modal-container"),
				h.Attribute("hx-swap", "innerHTML"),
			),
		),
	)
}

func positionCard(position repository.Position) *h.Element {
	yesShares := numericToFloat64(position.YesShares)
	noShares := numericToFloat64(position.NoShares)
	totalCost := numericToFloat64(position.TotalCost)

	return h.Div(
		h.Class("bg-base-200 rounded-lg p-4 mb-6"),
		h.H3(
			h.Class("font-semibold mb-2"),
			h.Text("Your Position"),
		),
		h.Div(
			h.Class("flex gap-6 text-sm"),
			h.If(yesShares > 0,
				h.Span(
					h.Class("text-success"),
					h.TextF("%.1f YES shares", yesShares),
				),
			),
			h.If(noShares > 0,
				h.Span(
					h.Class("text-error"),
					h.TextF("%.1f NO shares", noShares),
				),
			),
			h.Span(
				h.Class("text-base-content/60"),
				h.TextF("Total invested: %.0f credits", totalCost),
			),
		),
	)
}

func getStatusBadge(status string, resolvedOutcome pgtype.Text) *h.Element {
	switch status {
	case "open":
		return c.BadgeSuccess("Open")
	case "closed":
		return c.BadgeWarning("Closed")
	case "resolved":
		if resolvedOutcome.Valid && resolvedOutcome.String == "yes" {
			return c.BadgeInfo("Resolved YES")
		}
		return c.BadgeError("Resolved NO")
	default:
		return c.BadgeNeutral(status)
	}
}

func parseUUID(s string) pgtype.UUID {
	var uuid pgtype.UUID
	uuid.Scan(s)
	return uuid
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return f.Float64
}

func timeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		mins := int(diff.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	case diff < 7*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	default:
		return t.Format("Jan 2")
	}
}

func tradeTimeline(trades []repository.Trade) *h.Element {
	if len(trades) == 0 {
		return h.Empty()
	}

	// Limit to most recent 20 trades
	displayTrades := trades
	if len(trades) > 20 {
		displayTrades = trades[:20]
	}

	return h.Div(
		h.Class("bg-base-200 rounded-lg p-4 mb-6"),
		h.H3(
			h.Class("font-semibold mb-3"),
			h.Text("Trade Activity"),
		),
		h.Div(
			h.List(displayTrades, func(trade repository.Trade, index int) *h.Element {
				shares := numericToFloat64(trade.Shares)
				cost := numericToFloat64(trade.Cost)
				priceBefore := numericToFloat64(trade.PriceBefore) * 100
				priceAfter := numericToFloat64(trade.PriceAfter) * 100

				sideClass := "text-success"
				sideText := "YES"
				if strings.ToLower(trade.Side) == "no" {
					sideClass = "text-error"
					sideText = "NO"
				}

				return h.Div(
					h.Class("flex items-start justify-between py-3 border-b border-base-300 last:border-b-0"),
					h.Div(
						h.Class("flex-1"),
						h.Div(
							h.Class("flex items-center gap-2"),
							h.Span(
								h.Class("font-semibold "+sideClass),
								h.Text(sideText),
							),
							h.Span(
								h.Class("text-sm"),
								h.TextF("%.1f shares for %.0f credits", shares, cost),
							),
						),
						h.Div(
							h.Class("text-xs text-base-content/60 mt-1"),
							h.TextF("%.0f%% → %.0f%%", priceBefore, priceAfter),
						),
					),
					h.Span(
						h.Class("text-xs text-base-content/50"),
						h.Text(timeAgo(trade.CreatedAt.Time)),
					),
				)
			}),
		),
	)
}
