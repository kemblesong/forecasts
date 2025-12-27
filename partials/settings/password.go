package settings

import (
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func PasswordForm(message string, isSuccess bool) *h.Element {
	alertClass := "alert-error"
	if isSuccess {
		alertClass = "alert-success"
	}

	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitPassword)),
		h.HxTarget("#password-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(message != "",
			h.Div(
				h.Class("alert "+alertClass),
				h.Span(h.Text(message)),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Current Password")),
			),
			h.Input("current_password",
				h.Type("password"),
				h.Name("current_password"),
				h.Class("input input-bordered w-full"),
				h.Required(),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("New Password")),
			),
			h.Input("new_password",
				h.Type("password"),
				h.Name("new_password"),
				h.Class("input input-bordered w-full"),
				h.Required(),
				h.MinLength(8),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Confirm New Password")),
			),
			h.Input("confirm_password",
				h.Type("password"),
				h.Name("confirm_password"),
				h.Class("input input-bordered w-full"),
				h.Required(),
				h.MinLength(8),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary"),
			h.Text("Change Password"),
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
