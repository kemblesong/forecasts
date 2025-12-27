package settings

import (
	"strings"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func ProfileForm(currentName, successMsg string) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitProfile)),
		h.HxTarget("#profile-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(successMsg != "",
			h.Div(
				h.Class("alert alert-success"),
				h.Span(h.Text(successMsg)),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Display Name")),
			),
			h.Input("name",
				h.Type("text"),
				h.Name("name"),
				h.Value(currentName),
				h.Class("input input-bordered w-full"),
				h.Required(),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary"),
			h.Text("Update Profile"),
		),
	)
}

func ProfileFormWithError(currentName, errorMsg string) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitProfile)),
		h.HxTarget("#profile-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.Div(
			h.Class("alert alert-error"),
			h.Span(h.Text(errorMsg)),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Display Name")),
			),
			h.Input("name",
				h.Type("text"),
				h.Name("name"),
				h.Value(currentName),
				h.Class("input input-bordered w-full"),
				h.Required(),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary"),
			h.Text("Update Profile"),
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
				ProfileFormWithError(user.Name, "Name is required"),
			),
		)
	}

	_, err = authService.UpdateUserName(ctx.Request.Context(), user.ID, name)
	if err != nil {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("profile-form-container"),
				ProfileFormWithError(user.Name, "Failed to update profile"),
			),
		)
	}

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("profile-form-container"),
			ProfileForm(name, "Profile updated successfully"),
		),
	)
}
