package questions

import (
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/pages"
	"github.com/kemblesong/forecasts/partials/questions"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func New(ctx *h.RequestContext) *h.Page {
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
		pages.RootPage(
			pages.PageWithNavbar(user,
				h.Div(
				h.Class("container mx-auto p-4 max-w-2xl"),
				h.H1(
					h.Class("text-3xl font-bold mb-6"),
					h.Text("Create New Question"),
				),
				h.Div(
					h.Id("create-question-form-container"),
					questions.CreateQuestionForm("", "", "", ""),
				),
			),
			),
		),
	)
}
