package components

import "github.com/maddalax/htmgo/framework/h"

// Dropdown creates a dropdown menu.
func Dropdown(trigger *h.Element, items ...h.Ren) *h.Element {
	return h.Div(
		h.Class("dropdown"),
		h.Div(
			h.TabIndex(0),
			h.Role("button"),
			trigger,
		),
		h.Ul(
			h.TabIndex(0),
			h.Class("dropdown-content menu bg-base-100 rounded-box z-1 w-52 p-2 shadow-sm"),
			h.Fragment(items...),
		),
	)
}

// DropdownEnd creates a right-aligned dropdown menu.
func DropdownEnd(trigger *h.Element, items ...h.Ren) *h.Element {
	return h.Div(
		h.Class("dropdown dropdown-end"),
		h.Div(
			h.TabIndex(0),
			h.Role("button"),
			trigger,
		),
		h.Ul(
			h.TabIndex(0),
			h.Class("dropdown-content menu bg-base-100 rounded-box z-[1] mt-3 w-52 p-2 shadow-sm"),
			h.Fragment(items...),
		),
	)
}

// DropdownItem creates a dropdown menu item with a link.
func DropdownItem(href string, text string) *h.Element {
	return h.Li(
		h.A(
			h.Href(href),
			h.Text(text),
		),
	)
}

// DropdownItemElement creates a dropdown menu item with custom content.
func DropdownItemElement(children ...h.Ren) *h.Element {
	return h.Li(
		h.Fragment(children...),
	)
}
