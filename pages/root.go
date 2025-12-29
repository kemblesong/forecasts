package pages

import (
	"fmt"

	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/maddalax/htmgo/framework/h"
)

func RootPage(children ...h.Ren) h.Ren {
	return h.Html(
		h.HxExtension(h.BaseExtensions()),
		h.Attribute("data-theme", "dim"),
		h.Head(
			h.Meta("viewport", "width=device-width, initial-scale=1"),
			h.Meta("charset", "utf-8"),
			h.Title(h.Text("Forecasts - Internal Prediction Market")),
			h.Link("https://fonts.googleapis.com", "preconnect"),
			h.UnsafeRaw(`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>`),
			h.Link("https://fonts.googleapis.com/css2?family=Hanken+Grotesk:ital,wght@0,100..900;1,100..900&display=swap", "stylesheet"),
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
			h.Class("card w-full max-w-md bg-base-100 shadow-sm"),
			h.Div(
				h.Class("card-body"),
				h.Fragment(children...),
			),
		),
	)
}

func PageWithNavbar(user *repository.User, children ...h.Ren) h.Ren {
	return h.Fragment(
		Navbar(user),
		h.Main(
			h.Class("pt-6"),
			h.Fragment(children...),
		),
	)
}

func Navbar(user *repository.User) h.Ren {
	return h.Div(
		h.Class("navbar bg-base-100 shadow-sm"),
		h.Div(
			h.Class("flex-1 flex items-center gap-4"),
			h.A(
				h.Href("/"),
				h.Class("btn btn-ghost text-xl italic"),
				h.Text("Forecasts"),
			),
			h.A(
				h.Href("/questions/new"),
				h.Class("btn btn-primary btn-sm"),
				h.Text("New Question"),
			),
		),
		h.Div(
			h.Class("flex-none gap-2"),
			h.Div(
				h.Class("dropdown dropdown-end"),
				h.Div(
					h.TabIndex(0),
					h.Role("button"),
					h.Class("btn btn-ghost"),
					h.Text(user.Name),
					h.Span(
						h.Class("ml-2"),
						c.BadgePrimary(fmt.Sprintf("%d credits", user.CreditBalance)),
					),
				),
				h.Ul(
					h.TabIndex(0),
					h.Class("menu menu-sm dropdown-content bg-base-100 rounded-box z-[1] mt-3 w-52 p-2 shadow-sm"),
					h.Li(h.A(h.Href("/settings"), h.Text("User Settings"))),
					h.If(user.Role == "owner",
						h.Li(h.A(h.Href("/workspace/settings"), h.Text("Workspace Settings"))),
					),
					h.Li(
						h.Form(
							h.Method("POST"),
							h.Action("/logout"),
							h.Button(h.Type("submit"), h.Class("w-full text-left"), h.Text("Logout")),
						),
					),
				),
			),
		),
	)
}
