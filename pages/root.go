package pages

import (
	"github.com/maddalax/htmgo/framework/h"
)

func RootPage(children ...h.Ren) h.Ren {
	return h.Html(
		h.HxExtension(h.BaseExtensions()),
		h.Attribute("data-theme", "pastel"),
		h.Head(
			h.Meta("viewport", "width=device-width, initial-scale=1"),
			h.Meta("charset", "utf-8"),
			h.Title(h.Text("Forecasts - Internal Prediction Market")),
			h.Link("/public/main.css", "stylesheet"),
			h.Script("/public/htmgo.js"),
		),
		h.Body(
			h.Class("min-h-screen bg-base-200"),
			h.Fragment(children...),
		),
	)
}

func CenteredCard(children ...h.Ren) h.Ren {
	return h.Div(
		h.Class("min-h-screen flex items-center justify-center p-4"),
		h.Div(
			h.Class("card w-full max-w-md bg-base-100 shadow-xl"),
			h.Div(
				h.Class("card-body"),
				h.Fragment(children...),
			),
		),
	)
}
