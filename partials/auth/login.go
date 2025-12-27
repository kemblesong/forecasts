package auth

import (
	"net/http"

	c "github.com/kemblesong/forecasts/components"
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
			c.AlertError(errorMsg),
		),

		c.FormField("Email", "email",
			c.WithInputType("email"),
			c.WithPlaceholder("you@company.com"),
			c.WithRequired(),
		),

		c.FormField("Password", "password",
			c.WithInputType("password"),
			c.WithPlaceholder("********"),
			c.WithRequired(),
		),

		c.ButtonPrimary("Sign In",
			c.WithType("submit"),
			c.WithClass("w-full"),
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
	authService := htmgoservice.Get[service.AuthService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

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
