package auth

import (
	"net/http"
	"strings"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func JoinForm(inviteCode string, errorMsg string) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitJoin)),
		h.HxTarget("#join-form-container"),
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
				h.Span(h.Class("label-text"), h.Text("Invite Code")),
			),
			h.Input("invite_code",
				h.Type("text"),
				h.Name("invite_code"),
				h.Class("input input-bordered w-full font-mono uppercase"),
				h.Placeholder("ABC12345"),
				h.Required(),
				h.Value(inviteCode),
			),
		),

		h.Div(
			h.Class("form-control"),
			h.Label(
				h.Class("label"),
				h.Span(h.Class("label-text"), h.Text("Your Name")),
			),
			h.Input("name",
				h.Type("text"),
				h.Name("name"),
				h.Class("input input-bordered w-full"),
				h.Placeholder("John Doe"),
				h.Required(),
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
				h.MinLength(8),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary w-full"),
			h.Text("Join Workspace"),
		),
	)
}

func SubmitJoin(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	inviteCode := strings.ToUpper(strings.TrimSpace(ctx.FormValue("invite_code")))
	name := strings.TrimSpace(ctx.FormValue("name"))
	email := strings.TrimSpace(ctx.FormValue("email"))
	password := ctx.FormValue("password")

	if inviteCode == "" || name == "" || email == "" || password == "" {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("join-form-container"),
				JoinForm(inviteCode, "All fields are required"),
			),
		)
	}

	if len(password) < 8 {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("join-form-container"),
				JoinForm(inviteCode, "Password must be at least 8 characters"),
			),
		)
	}

	locator := ctx.ServiceLocator()
	workspaceService := *htmgoservice.Get[*service.WorkspaceService](locator)
	cfg := *htmgoservice.Get[*service.AppConfig](locator)

	_, _, session, err := workspaceService.JoinByInviteCode(ctx.Request.Context(), inviteCode, email, password, name)
	if err != nil {
		errMsg := "Something went wrong. Please try again."
		if err == service.ErrInvalidInviteCode {
			errMsg = "Invalid invite code"
		} else if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			errMsg = "Email already registered"
		}
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("join-form-container"),
				JoinForm(inviteCode, errMsg),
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
