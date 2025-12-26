package pages

import (
	"github.com/kemblesong/forecasts/partials/auth"
	"github.com/maddalax/htmgo/framework/h"
)

func Login(ctx *h.RequestContext) *h.Page {
	return h.NewPage(
		RootPage(
			CenteredCard(
				h.H1(
					h.Class("card-title text-2xl font-bold mb-2"),
					h.Text("Welcome Back"),
				),
				h.P(
					h.Class("text-base-content/70 mb-6"),
					h.Text("Sign in to your prediction market"),
				),
				h.Div(
					h.Id("login-form-container"),
					auth.LoginForm(""),
				),
				h.Div(
					h.Class("divider"),
					h.Text("OR"),
				),
				h.Div(
					h.Class("text-center space-y-2"),
					h.A(
						h.Href("/signup"),
						h.Class("link link-primary"),
						h.Text("Create a new workspace"),
					),
					h.Br(),
					h.A(
						h.Href("/join"),
						h.Class("link link-secondary"),
						h.Text("Join with invite code"),
					),
				),
			),
		),
	)
}
