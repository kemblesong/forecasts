package components

import "github.com/maddalax/htmgo/framework/h"

// Alert creates an alert with the specified type and message.
// Valid types: info, success, warning, error
func Alert(alertType string, message string) *h.Element {
	return h.Div(
		h.Role("alert"),
		h.Class("alert alert-"+alertType),
		h.Span(h.Text(message)),
	)
}

// AlertError creates an error alert.
func AlertError(message string) *h.Element {
	return Alert("error", message)
}

// AlertSuccess creates a success alert.
func AlertSuccess(message string) *h.Element {
	return Alert("success", message)
}

// AlertWarning creates a warning alert.
func AlertWarning(message string) *h.Element {
	return Alert("warning", message)
}

// AlertInfo creates an info alert.
func AlertInfo(message string) *h.Element {
	return Alert("info", message)
}
