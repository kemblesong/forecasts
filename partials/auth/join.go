package auth

import (
	"net/http"
	"strings"

	c "github.com/kemblesong/forecasts/components"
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
			c.AlertError(errorMsg),
		),

		c.FormField("Invite Code", "invite_code",
			c.WithPlaceholder("ABC12345"),
			c.WithRequired(),
			c.WithValue(inviteCode),
			c.WithInputClass("font-mono uppercase"),
		),

		c.FormField("Your Name", "name",
			c.WithPlaceholder("John Doe"),
			c.WithRequired(),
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
			c.WithMinLength(8),
		),

		c.ButtonPrimary("Join Workspace",
			c.WithType("submit"),
			c.WithClass("w-full"),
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
	workspaceService := htmgoservice.Get[service.WorkspaceService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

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
