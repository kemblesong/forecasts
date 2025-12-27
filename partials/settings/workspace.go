package settings

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func WorkspaceNameForm(currentName, message string, isSuccess bool) *h.Element {
	alertClass := "alert-error"
	if isSuccess {
		alertClass = "alert-success"
	}

	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitWorkspaceName)),
		h.HxTarget("#workspace-name-form-container"),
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
				h.Span(h.Class("label-text"), h.Text("Workspace Name")),
			),
			h.Input("workspace_name",
				h.Type("text"),
				h.Name("workspace_name"),
				h.Value(currentName),
				h.Class("input input-bordered w-full"),
				h.Required(),
			),
		),

		h.Button(
			h.Type("submit"),
			h.Class("btn btn-primary"),
			h.Text("Update Name"),
		),
	)
}

func SubmitWorkspaceName(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	workspaceService := htmgoservice.Get[service.WorkspaceService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	if user.Role != "owner" {
		return h.RedirectPartial("/")
	}

	name := strings.TrimSpace(ctx.FormValue("workspace_name"))
	if name == "" {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("workspace-name-form-container"),
				WorkspaceNameForm("", "Workspace name is required", false),
			),
		)
	}

	_, err = workspaceService.UpdateWorkspaceName(ctx.Request.Context(), user.WorkspaceID, user.ID, name)
	if err != nil {
		return h.SwapManyPartial(ctx,
			h.Div(
				h.Id("workspace-name-form-container"),
				WorkspaceNameForm(name, "Failed to update workspace name", false),
			),
		)
	}

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("workspace-name-form-container"),
			WorkspaceNameForm(name, "Workspace name updated successfully", true),
		),
	)
}

func InviteLinkSection(inviteLink string) *h.Element {
	return h.Div(
		h.Class("space-y-4"),

		h.P(
			h.Class("text-sm text-base-content/70"),
			h.Text("Share this link with team members to invite them to your workspace."),
		),

		h.Div(
			h.Class("flex gap-2"),
			h.Input("invite_link",
				h.Type("text"),
				h.Value(inviteLink),
				h.Class("input input-bordered w-full font-mono text-sm"),
				h.Attribute("readonly", "true"),
				h.Id("invite-link-input"),
			),
			h.Button(
				h.Type("button"),
				h.Class("btn btn-outline"),
				h.Id("copy-btn"),
				h.Attribute("onclick", "navigator.clipboard.writeText(document.getElementById('invite-link-input').value); this.textContent = 'Copied!'; setTimeout(() => this.textContent = 'Copy', 2000)"),
				h.Text("Copy"),
			),
		),

		h.Div(
			h.Class("divider"),
		),

		h.Div(
			h.Class("flex items-center justify-between"),
			h.Div(
				h.P(
					h.Class("font-medium"),
					h.Text("Regenerate Invite Code"),
				),
				h.P(
					h.Class("text-sm text-base-content/70"),
					h.Text("This will invalidate the current invite link."),
				),
			),
			h.Form(
				h.Post(h.GetPartialPath(SubmitRegenerateInviteCode)),
				h.HxTarget("#invite-link-container"),
				h.Attribute("hx-swap", "outerHTML"),
				h.Button(
					h.Type("submit"),
					h.Class("btn btn-warning"),
					h.Text("Regenerate"),
				),
			),
		),
	)
}

func SubmitRegenerateInviteCode(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	workspaceService := htmgoservice.Get[service.WorkspaceService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	if user.Role != "owner" {
		return h.RedirectPartial("/")
	}

	workspace, err := workspaceService.RegenerateInviteCode(ctx.Request.Context(), user.WorkspaceID, user.ID)
	if err != nil {
		return nil
	}

	newInviteLink := fmt.Sprintf("%s/join?code=%s", getBaseURL(ctx.Request), workspace.InviteCode)

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("invite-link-container"),
			InviteLinkSection(newInviteLink),
		),
	)
}

func getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
