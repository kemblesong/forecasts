package auth

import (
	"net/http"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func LoginForm(errorMsg string) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitLogin)),
		h.HxTarget("#login-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(errorMsg != "",
			h.Div(
				h.Class("alert alert-error"),
				h.Span(h.Text(errorMsg)),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Email")),
			),
			h.Input("email",
				h.Type("email"),
				h.Name("email"),
				h.Class("input input-bordered w-full"),
				h.Placeholder("you@company.com"),
				h.Required(),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Password")),
			),
			h.Input("password",
				h.Type("password"),
				h.Name("password"),
				h.Class("input input-bordered w-full"),
				h.Placeholder("********"),
				h.Required(),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary w-full"),
			h.Text("Sign In"),
		),
	)
}

func SubmitLogin(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	email := ctx.FormValue("email")
	password := ctx.FormValue("password")

	locator := ctx.ServiceLocator()
	authService := *htmgoservice.Get[*service.AuthService](locator)
	cfg := *htmgoservice.Get[*service.AppConfig](locator)

	session, err := authService.Login(ctx.Request.Context(), email, password)
	if err != nil {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("login-form-container"),
				LoginForm("Invalid email or password"),
			),
		)
	}

	http.SetCookie(ctx.Response, &http.Cookie{
		Name:     cfg.CookieName,
		Value:    session.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(cfg.SessionDuration.Seconds()),
	})

	return h.RedirectPartial("/")
}
