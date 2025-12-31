package handler

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
)

// Render renders a templ component to the response writer.
func Render(w http.ResponseWriter, r *http.Request, component templ.Component) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return component.Render(r.Context(), w)
}

// RenderWithContext renders a templ component with a custom context.
func RenderWithContext(ctx context.Context, w http.ResponseWriter, component templ.Component) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	return component.Render(ctx, w)
}

// HXRedirect sends an HTMX redirect header.
// Use this when handling HTMX requests that should redirect the browser.
func HXRedirect(w http.ResponseWriter, path string) {
	w.Header().Set("HX-Redirect", path)
	w.WriteHeader(http.StatusOK)
}

// HXRefresh sends an HTMX refresh header.
// Use this when the page should be fully refreshed after an HTMX request.
func HXRefresh(w http.ResponseWriter) {
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}

// HXTrigger sends an HTMX trigger header.
// Use this to trigger client-side events after an HTMX request.
func HXTrigger(w http.ResponseWriter, event string) {
	w.Header().Set("HX-Trigger", event)
}

// HXReswap changes the swap behavior for an HTMX response.
func HXReswap(w http.ResponseWriter, swap string) {
	w.Header().Set("HX-Reswap", swap)
}

// HXRetarget changes the target element for an HTMX response.
func HXRetarget(w http.ResponseWriter, target string) {
	w.Header().Set("HX-Retarget", target)
}

// IsHXRequest checks if the request is an HTMX request.
func IsHXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}
