package pages

import (
	"github.com/kemblesong/forecasts/partials/auth"
	"github.com/maddalax/htmgo/framework/h"
)

func Signup(ctx *h.RequestContext) *h.Page {
	return h.NewPage(
		RootPage(
			CenteredCard(
				h.H1(
					h.Class("card-title text-2xl font-bold mb-2"),
					h.Text("Create Your Workspace"),
				),
				h.P(
					h.Class("text-base-content/70 mb-6"),
					h.Text("Start your team's prediction market"),
				),
				h.Div(
					h.Id("signup-form-container"),
					auth.SignupForm(""),
				),
				h.Div(
					h.Class("divider"),
					h.Text("OR"),
				),
				h.Div(
					h.Class("text-center"),
					h.A(
						h.Href("/login"),
						h.Class("link link-primary"),
						h.Text("Already have an account? Sign in"),
					),
				),
			),
		),
	)
}
