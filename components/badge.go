package components

import "github.com/maddalax/htmgo/framework/h"

// Badge creates a badge with the specified variant.
// Valid variants: neutral, primary, secondary, accent, ghost, info, success, warning, error
func Badge(text string, variant string) *h.Element {
	return h.Span(
		h.Class("badge badge-"+variant),
		h.Text(text),
	)
}

// BadgePrimary creates a primary badge.
func BadgePrimary(text string) *h.Element {
	return Badge(text, "primary")
}

// BadgeGhost creates a ghost badge.
func BadgeGhost(text string) *h.Element {
	return Badge(text, "ghost")
}

// BadgeNeutral creates a neutral badge.
func BadgeNeutral(text string) *h.Element {
	return Badge(text, "neutral")
}

// BadgeSecondary creates a secondary badge.
func BadgeSecondary(text string) *h.Element {
	return Badge(text, "secondary")
}

// BadgeAccent creates an accent badge.
func BadgeAccent(text string) *h.Element {
	return Badge(text, "accent")
}

// BadgeInfo creates an info badge.
func BadgeInfo(text string) *h.Element {
	return Badge(text, "info")
}

// BadgeSuccess creates a success badge.
func BadgeSuccess(text string) *h.Element {
	return Badge(text, "success")
}

// BadgeWarning creates a warning badge.
func BadgeWarning(text string) *h.Element {
	return Badge(text, "warning")
}

// BadgeError creates an error badge.
func BadgeError(text string) *h.Element {
	return Badge(text, "error")
}
