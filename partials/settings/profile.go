package settings

import (
	"strings"

	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func ProfileForm(currentName, message string, isSuccess bool) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitProfile)),
		h.HxTarget("#profile-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(message != "" && isSuccess,
			c.AlertSuccess(message),
		),
		h.If(message != "" && !isSuccess,
			c.AlertError(message),
		),

		c.FormField("Display Name", "name",
			c.WithValue(currentName),
			c.WithRequired(),
		),

		c.ButtonPrimary("Update Profile",
			c.WithType("submit"),
		),
	)
}

func SubmitProfile(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	name := strings.TrimSpace(ctx.FormValue("name"))
	if name == "" {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("profile-form-container"),
				ProfileForm(user.Name, "Name is required", false),
			),
		)
	}

	_, err = authService.UpdateUserName(ctx.Request.Context(), user.ID, name)
	if err != nil {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("profile-form-container"),
				ProfileForm(user.Name, "Failed to update profile", false),
			),
		)
	}

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("profile-form-container"),
			ProfileForm(name, "Profile updated successfully", true),
		),
	)
}
