package pages

import (
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/partials/settings"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func Settings(ctx *h.RequestContext) *h.Page {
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
			PageWithNavbar(user,
				h.Div(
				h.Class("container mx-auto p-4 max-w-2xl"),
				h.H1(
					h.Class("text-3xl font-bold mb-6"),
					h.Text("User Settings"),
				),

				h.Div(
					h.Class("mb-6"),
					c.SettingsCard("Profile",
						h.Div(
							h.Id("profile-form-container"),
							settings.ProfileForm(user.Name, "", false),
						),
					),
				),

				c.SettingsCard("Change Password",
					h.Div(
						h.Id("password-form-container"),
						settings.PasswordForm("", false),
					),
				),
			),
			),
		),
	)
}
