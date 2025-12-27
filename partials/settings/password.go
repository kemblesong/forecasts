package settings

import (
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func PasswordForm(message string, isSuccess bool) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitPassword)),
		h.HxTarget("#password-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(message != "" && isSuccess,
			c.AlertSuccess(message),
		),
		h.If(message != "" && !isSuccess,
			c.AlertError(message),
		),

		c.FormField("Current Password", "current_password",
			c.WithInputType("password"),
			c.WithRequired(),
		),

		c.FormField("New Password", "new_password",
			c.WithInputType("password"),
			c.WithRequired(),
			c.WithMinLength(8),
		),

		c.FormField("Confirm New Password", "confirm_password",
			c.WithInputType("password"),
			c.WithRequired(),
			c.WithMinLength(8),
		),

		c.ButtonPrimary("Change Password",
			c.WithType("submit"),
		),
	)
}

func SubmitPassword(ctx *h.RequestContext) *h.Partial {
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

	currentPassword := ctx.FormValue("current_password")
	newPassword := ctx.FormValue("new_password")
	confirmPassword := ctx.FormValue("confirm_password")

	if currentPassword == "" || newPassword == "" || confirmPassword == "" {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("password-form-container"),
				PasswordForm("All fields are required", false),
			),
		)
	}

	if len(newPassword) < 8 {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("password-form-container"),
				PasswordForm("New password must be at least 8 characters", false),
			),
		)
	}

	if newPassword != confirmPassword {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("password-form-container"),
				PasswordForm("New passwords do not match", false),
			),
		)
	}

	err = authService.ChangePassword(ctx.Request.Context(), user.ID, currentPassword, newPassword)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			return h.SwapManyPartial(ctx,
				h.Div(
					h.Id("password-form-container"),
					PasswordForm("Current password is incorrect", false),
				),
			)
		}
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("password-form-container"),
				PasswordForm("Failed to change password", false),
			),
		)
	}

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("password-form-container"),
			PasswordForm("Password changed successfully", true),
		),
	)
}
