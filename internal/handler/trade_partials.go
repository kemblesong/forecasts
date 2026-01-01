package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/templates/components"
	"github.com/kemblesong/forecasts/templates/partials/trades"
)

// TradePartialHandler handles trade-related partial requests using templ templates.
type TradePartialHandler struct {
	auth   *service.AuthService
	trade  *service.TradeService
	config *service.AppConfig
}

// NewTradePartialHandler creates a new TradePartialHandler.
func NewTradePartialHandler(authService *service.AuthService, tradeService *service.TradeService, config *service.AppConfig) *TradePartialHandler {
	return &TradePartialHandler{
		auth:   authService,
		trade:  tradeService,
		config: config,
	}
}

// getUser retrieves the authenticated user from the request.
// Returns nil if not authenticated.
func (h *TradePartialHandler) getUser(r *http.Request) (*repository.User, error) {
	cookie, err := r.Cookie(h.config.CookieName)
	if err != nil {
		return nil, err
	}
	return h.auth.ValidateSession(r.Context(), cookie.Value)
}

// BuyModal handles GET requests to display the buy modal.
func (h *TradePartialHandler) BuyModal(w http.ResponseWriter, r *http.Request) {
	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.URL.Query().Get("question_id")
	side := r.URL.Query().Get("side")

	if side != "yes" && side != "no" {
		Render(w, r, components.AlertError("Invalid side parameter"))
		return
	}

	// Get preview with 1 credit just to get current price
	preview, err := h.trade.GetTradePreview(r.Context(), user.ID, parseUUID(questionID), 1, side)
	if err != nil {
		Render(w, r, components.AlertError(err.Error()))
		return
	}

	data := trades.BuyModalData{
		QuestionID:   questionID,
		Side:         side,
		CurrentPrice: preview.CurrentPrice,
		UserBalance:  user.CreditBalance,
	}

	Render(w, r, trades.BuyModal(data))
}

// TradePreview handles POST requests to calculate and return the trade preview.
func (h *TradePartialHandler) TradePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, err := h.getUser(r)
	if err != nil {
		Render(w, r, trades.TradePreviewError("Please log in"))
		return
	}

	questionID := r.FormValue("question_id")
	side := r.FormValue("side")
	creditsStr := r.FormValue("credits")

	credits, err := strconv.ParseFloat(creditsStr, 64)
	if err != nil || credits <= 0 {
		Render(w, r, trades.TradePreviewError("Enter a valid amount"))
		return
	}

	if int32(credits) > user.CreditBalance {
		Render(w, r, trades.TradePreviewError("Insufficient balance"))
		return
	}

	preview, err := h.trade.GetTradePreview(r.Context(), user.ID, parseUUID(questionID), credits, side)
	if err != nil {
		Render(w, r, trades.TradePreviewError(err.Error()))
		return
	}

	Render(w, r, trades.TradePreviewSection(preview))
}

// SubmitTrade handles POST requests to execute a trade.
func (h *TradePartialHandler) SubmitTrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.FormValue("question_id")
	side := r.FormValue("side")
	creditsStr := r.FormValue("credits")

	credits, err := strconv.ParseFloat(creditsStr, 64)
	if err != nil || credits <= 0 {
		Render(w, r, trades.TradeError("Invalid amount"))
		return
	}

	_, err = h.trade.ExecuteTrade(r.Context(), user.ID, parseUUID(questionID), credits, side)
	if err != nil {
		Render(w, r, trades.TradeError(err.Error()))
		return
	}

	HXRedirect(w, fmt.Sprintf("/questions/%s", questionID))
}

// SellModal handles GET requests to display the sell modal.
func (h *TradePartialHandler) SellModal(w http.ResponseWriter, r *http.Request) {
	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.URL.Query().Get("question_id")
	side := r.URL.Query().Get("side")

	if side != "yes" && side != "no" {
		Render(w, r, components.AlertError("Invalid side parameter"))
		return
	}

	// Get sell preview with 1 share to get current price and max shares
	preview, err := h.trade.GetSellPreview(r.Context(), user.ID, parseUUID(questionID), 1, side)
	if err != nil {
		Render(w, r, components.AlertError(err.Error()))
		return
	}

	data := trades.SellModalData{
		QuestionID:   questionID,
		Side:         side,
		CurrentPrice: preview.CurrentPrice,
		MaxShares:    preview.MaxShares,
	}

	Render(w, r, trades.SellModal(data))
}

// SellPreview handles POST requests to calculate and return the sell preview.
func (h *TradePartialHandler) SellPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, err := h.getUser(r)
	if err != nil {
		Render(w, r, trades.SellPreviewError("Please log in"))
		return
	}

	questionID := r.FormValue("question_id")
	side := r.FormValue("side")
	sharesStr := r.FormValue("shares")

	shares, err := strconv.ParseFloat(sharesStr, 64)
	if err != nil || shares <= 0 {
		Render(w, r, trades.SellPreviewError("Enter a valid amount"))
		return
	}

	preview, err := h.trade.GetSellPreview(r.Context(), user.ID, parseUUID(questionID), shares, side)
	if err != nil {
		Render(w, r, trades.SellPreviewError(err.Error()))
		return
	}

	Render(w, r, trades.SellPreviewSection(preview))
}

// SubmitSell handles POST requests to execute a sell.
func (h *TradePartialHandler) SubmitSell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	user, err := h.getUser(r)
	if err != nil {
		HXRedirect(w, "/login")
		return
	}

	questionID := r.FormValue("question_id")
	side := r.FormValue("side")
	sharesStr := r.FormValue("shares")

	shares, err := strconv.ParseFloat(sharesStr, 64)
	if err != nil || shares <= 0 {
		Render(w, r, trades.SellError("Invalid amount"))
		return
	}

	_, err = h.trade.ExecuteSell(r.Context(), user.ID, parseUUID(questionID), shares, side)
	if err != nil {
		Render(w, r, trades.SellError(err.Error()))
		return
	}

	HXRedirect(w, fmt.Sprintf("/questions/%s", questionID))
}
