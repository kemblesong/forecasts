package pages

import (
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func Index(ctx *h.RequestContext) *h.Page {
	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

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

	return h.NewPage(
		RootPage(
			Navbar(user),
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
