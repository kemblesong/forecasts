package components

import "github.com/maddalax/htmgo/framework/h"

// Card creates a card container.
func Card(children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("card bg-base-100 shadow-sm"),
		h.Fragment(children...),
	)
}

// CardBody creates a card body section.
func CardBody(children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("card-body"),
		h.Fragment(children...),
	)
}

// CardTitle creates a card title.
func CardTitle(text string) *h.Element {
	return h.H2(
		h.Class("card-title"),
		h.Text(text),
	)
}

// CardActions creates a card actions section.
func CardActions(children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("card-actions"),
		h.Fragment(children...),
	)
}

// CardWithTitle creates a card with a title and body.
func CardWithTitle(title string, children ...h.Ren) *h.Element {
	bodyChildren := []h.Ren{CardTitle(title)}
	bodyChildren = append(bodyChildren, children...)

	return Card(
		CardBody(bodyChildren...),
	)
}

// CenteredCard creates a centered card for auth pages.
// Includes full-screen centering with proper sizing.
func CenteredCard(children ...h.Ren) h.Ren {
	return h.Div(
		h.Class("min-h-screen flex items-center justify-center p-4"),
		h.Div(
			h.Class("card w-full max-w-md bg-base-100 shadow-sm"),
			h.Div(
				h.Class("card-body"),
				h.Fragment(children...),
			),
		),
	)
}

// SettingsCard creates a card for settings sections.
func SettingsCard(title string, children ...h.Ren) *h.Element {
	return h.Div(
		h.Class("card bg-base-100 shadow-sm"),
		h.Div(
			h.Class("card-body"),
			h.H2(h.Class("card-title"), h.Text(title)),
			h.Fragment(children...),
		),
	)
}
