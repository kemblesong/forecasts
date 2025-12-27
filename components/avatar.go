package components

import "github.com/maddalax/htmgo/framework/h"

// Avatar creates a placeholder avatar with initials.
// Uses default size of w-10.
func Avatar(initials string) *h.Element {
	return AvatarWithSize(initials, "w-10")
}

// AvatarWithSize creates a placeholder avatar with initials and custom size.
// Size should be a Tailwind width class (e.g., "w-8", "w-10", "w-12", "w-24").
func AvatarWithSize(initials string, size string) *h.Element {
	return h.Div(
		h.Class("avatar avatar-placeholder"),
		h.Div(
			h.Class("bg-neutral text-neutral-content "+size+" rounded-full"),
			h.Span(h.Text(initials)),
		),
	)
}
