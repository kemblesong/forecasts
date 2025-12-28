package trades

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

// BuyModal renders the buy modal for trading
func BuyModal(ctx *h.RequestContext) *h.Partial {
	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	tradeService := htmgoservice.Get[service.TradeService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	// Authenticate user
	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	// Get parameters
	questionID := ctx.QueryParam("question_id")
	side := ctx.QueryParam("side")

	if side != "yes" && side != "no" {
		return h.NewPartial(c.AlertError("Invalid side parameter"))
	}

	// Get preview with 0 credits just to get current price and balance
	preview, err := tradeService.GetTradePreview(ctx.Request.Context(), user.ID, parseUUID(questionID), 1, side)
	if err != nil {
		return h.NewPartial(c.AlertError(err.Error()))
	}

	sideUpper := strings.ToUpper(side)
	btnVariant := "success"
	if side == "no" {
		btnVariant = "error"
	}

	return h.NewPartial(
		h.Div(
			c.Modal("buy-modal",
				c.ModalBox(
					c.ModalTitle(fmt.Sprintf("Buy %s Shares", sideUpper)),

					// Current price display
					h.P(
						h.Class("text-base-content/70 mt-2"),
						h.TextF("Current price: %.0f%% implied probability", preview.CurrentPrice*100),
					),

					// Form
					h.Form(
						h.Id("buy-form"),
						h.Post(h.GetPartialPath(SubmitTrade)),
						h.HxTarget("#buy-modal-container"),
						h.Attribute("hx-swap", "innerHTML"),

						// Hidden fields
						h.Input("hidden", h.Name("question_id"), h.Value(questionID)),
						h.Input("hidden", h.Name("side"), h.Value(side)),

						// Credits input with live preview
						h.Div(
							h.Class("mt-4"),
							c.FormField("Credits to spend", "credits",
								c.WithInputType("number"),
								c.WithPlaceholder("50"),
								c.WithRequired(),
								c.WithInputAttrs(
									h.Attribute("min", "1"),
									h.Attribute("max", fmt.Sprintf("%d", user.CreditBalance)),
									h.Attribute("hx-post", h.GetPartialPath(TradePreview)),
									h.Attribute("hx-trigger", "input changed delay:300ms"),
									h.Attribute("hx-target", "#trade-preview"),
									h.Attribute("hx-include", "#buy-form"),
								),
							),
						),

						// Preview section (updated via HTMX)
						h.Div(
							h.Id("trade-preview"),
							h.Class("py-4 text-base-content/50"),
							h.Text("Enter credits to see preview"),
						),

						// User balance
						h.P(
							h.Class("text-sm mt-2"),
							h.TextF("Your balance: %d credits", user.CreditBalance),
						),

						// Action buttons
						c.ModalAction(
							c.ModalCancelButton("Cancel"),
							c.Button("Confirm",
								c.WithVariant(btnVariant),
								c.WithType("submit"),
							),
						),
					),
				),
				c.ModalBackdrop(),
			),
			// Auto-open the modal
			h.Script("document.getElementById('buy-modal').showModal()"),
		),
	)
}

// TradePreview returns the preview section with calculated values
func TradePreview(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	tradeService := htmgoservice.Get[service.TradeService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	// Authenticate user
	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.NewPartial(previewError("Please log in"))
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.NewPartial(previewError("Session expired"))
	}

	// Get form values
	questionID := ctx.FormValue("question_id")
	side := ctx.FormValue("side")
	creditsStr := ctx.FormValue("credits")

	credits, err := strconv.ParseFloat(creditsStr, 64)
	if err != nil || credits <= 0 {
		return h.NewPartial(previewError("Enter a valid amount"))
	}

	// Check balance
	if int32(credits) > user.CreditBalance {
		return h.NewPartial(previewError("Insufficient balance"))
	}

	// Get preview
	preview, err := tradeService.GetTradePreview(ctx.Request.Context(), user.ID, parseUUID(questionID), credits, side)
	if err != nil {
		return h.NewPartial(previewError(err.Error()))
	}

	return h.NewPartial(previewSection(preview))
}

// SubmitTrade executes the trade
func SubmitTrade(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	tradeService := htmgoservice.Get[service.TradeService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	// Authenticate user
	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	// Get form values
	questionID := ctx.FormValue("question_id")
	side := ctx.FormValue("side")
	creditsStr := ctx.FormValue("credits")

	credits, err := strconv.ParseFloat(creditsStr, 64)
	if err != nil || credits <= 0 {
		return h.NewPartial(tradeError("Invalid amount"))
	}

	// Execute trade
	_, err = tradeService.ExecuteTrade(ctx.Request.Context(), user.ID, parseUUID(questionID), credits, side)
	if err != nil {
		return h.NewPartial(tradeError(err.Error()))
	}

	// Success - close modal and refresh page
	return h.NewPartial(
		h.Div(
			// Close modal script
			h.Script("document.getElementById('buy-modal').close()"),
			// Trigger page refresh to show updated data
			h.Script(fmt.Sprintf("window.location.href = '/questions/%s'", questionID)),
		),
	)
}

func previewSection(preview *service.TradePreview) *h.Element {
	return h.Div(
		h.Class("py-4 space-y-1 text-sm"),
		h.P(h.TextF("You receive: %.1f shares", preview.SharesReceived)),
		h.P(h.TextF("New probability: %.0f%%", preview.NewPrice*100)),
		h.P(h.TextF("Payout if %s wins: %.0f credits", strings.ToUpper(preview.Side), preview.PotentialPayout)),
	)
}

func previewError(msg string) *h.Element {
	return h.Div(
		h.Class("py-4 text-error text-sm"),
		h.Text(msg),
	)
}

func tradeError(msg string) *h.Element {
	return h.Div(
		c.Modal("buy-modal",
			c.ModalBox(
				c.ModalTitle("Trade Failed"),
				h.Div(
					h.Class("py-4"),
					c.AlertError(msg),
				),
				c.ModalAction(
					c.ModalCancelButton("Close"),
				),
			),
			c.ModalBackdrop(),
		),
		h.Script("document.getElementById('buy-modal').showModal()"),
	)
}

func parseUUID(s string) pgtype.UUID {
	var uuid pgtype.UUID
	uuid.Scan(s)
	return uuid
}
