package pages

import (
	"github.com/kemblesong/forecasts/partials/auth"
	"github.com/maddalax/htmgo/framework/h"
)

func Join(ctx *h.RequestContext) *h.Page {
	inviteCode := ctx.QueryParam("code")

	return h.NewPage(
		RootPage(
			CenteredCard(
				h.H1(
					h.Class("card-title text-2xl font-bold mb-2"),
					h.Text("Join a Workspace"),
				),
				h.P(
					h.Class("text-base-content/70 mb-6"),
					h.Text("Enter your invite code to join an existing prediction market"),
				),
				h.Div(
					h.Id("join-form-container"),
					auth.JoinForm(inviteCode, ""),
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
						h.Text("Create your own workspace"),
					),
					h.Br(),
					h.A(
						h.Href("/login"),
						h.Class("link link-secondary"),
						h.Text("Already have an account? Sign in"),
					),
				),
			),
		),
	)
}
