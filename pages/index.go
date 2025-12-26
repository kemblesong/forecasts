package pages

import (
	"github.com/kemblesong/forecasts/internal/handler"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func Index(ctx *h.RequestContext) *h.Page {
	locator := ctx.ServiceLocator()
	authService := *htmgoservice.Get[*service.AuthService](locator)
	cfg := *htmgoservice.Get[*service.AppConfig](locator)

	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		ctx.Redirect("/login", 302)
		return nil
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		ctx.Redirect("/login", 302)
		return nil
	}

	_ = handler.GetUser // imported for future use

	return h.NewPage(
		RootPage(
			h.Div(
				h.Class("navbar bg-base-100 shadow-lg"),
				h.Div(
					h.Class("flex-1"),
					h.A(
						h.Href("/"),
						h.Class("btn btn-ghost text-xl"),
						h.Text("Forecasts"),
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
								h.Class("badge badge-primary ml-2"),
								h.TextF("%d credits", user.CreditBalance),
							),
						),
						h.Ul(
							h.TabIndex(0),
							h.Class("menu menu-sm dropdown-content bg-base-100 rounded-box z-[1] mt-3 w-52 p-2 shadow"),
							h.Li(
								h.Form(
									h.Method("POST"),
									h.Action("/logout"),
									h.Button(
										h.Type("submit"),
										h.Class("w-full text-left"),
										h.Text("Logout"),
									),
								),
							),
						),
					),
				),
			),
			h.Div(
				h.Class("container mx-auto p-4"),
				h.Div(
					h.Class("hero bg-base-200 rounded-box p-8"),
					h.Div(
						h.Class("hero-content text-center"),
						h.Div(
							h.Class("max-w-md"),
							h.H1(
								h.Class("text-4xl font-bold"),
								h.TextF("Welcome, %s!", user.Name),
							),
							h.P(
								h.Class("py-6"),
								h.Text("Your prediction market dashboard. Create questions, buy shares, and track your predictions."),
							),
							h.P(
								h.Class("text-sm text-base-content/70"),
								h.Text("Questions and trading features coming soon..."),
							),
						),
					),
				),
			),
		),
	)
}
