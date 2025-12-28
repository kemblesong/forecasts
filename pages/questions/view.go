package questions

import (
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/pages"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

// View displays a question detail page.
// Route: /questions/{id} (manually registered in main.go)
func View(ctx *h.RequestContext) *h.Page {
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

	questionID := ctx.Request.PathValue("id")

	return h.NewPage(
		pages.RootPage(
			pages.PageWithNavbar(user,
				h.Div(
				h.Class("container mx-auto p-4"),
				h.H1(
					h.Class("text-3xl font-bold mb-6"),
					h.Text("Question Details"),
				),
				h.P(
					h.Class("text-base-content/70"),
					h.TextF("Question ID: %s", questionID),
				),
				h.P(
					h.Class("text-base-content/70 mt-4"),
					h.Text("Trading interface coming soon..."),
				),
				h.A(
					h.Href("/"),
					h.Class("btn btn-ghost mt-4"),
					h.Text("Back to Dashboard"),
				),
			),
			),
		),
	)
}
