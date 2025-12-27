package workspace

import (
	"fmt"

	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/pages"
	"github.com/kemblesong/forecasts/partials/settings"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func Settings(ctx *h.RequestContext) *h.Page {
	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	workspaceService := htmgoservice.Get[service.WorkspaceService](locator)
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

	// Only owners can access workspace settings
	if user.Role != "owner" {
		ctx.Redirect("/", 302)
		return nil
	}

	workspace, err := workspaceService.GetWorkspaceByID(ctx.Request.Context(), user.WorkspaceID)
	if err != nil {
		ctx.Redirect("/", 302)
		return nil
	}

	users, err := workspaceService.GetWorkspaceUsers(ctx.Request.Context(), user.WorkspaceID)
	if err != nil {
		ctx.Redirect("/", 302)
		return nil
	}

	// Build invite link
	scheme := "http"
	if ctx.Request.TLS != nil {
		scheme = "https"
	}
	if proto := ctx.Request.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	inviteLink := fmt.Sprintf("%s://%s/join?code=%s", scheme, ctx.Request.Host, workspace.InviteCode)

	return h.NewPage(
		pages.RootPage(
			pages.Navbar(user),
			h.Div(
				h.Class("container mx-auto p-4 max-w-2xl"),
				h.H1(
					h.Class("text-3xl font-bold mb-6"),
					h.Text("Workspace Settings"),
				),

				// Workspace Name Section
				h.Div(
					h.Class("card bg-base-100 shadow-sm mb-6"),
					h.Div(
						h.Class("card-body"),
						h.H2(
							h.Class("card-title"),
							h.Text("Workspace Name"),
						),
						h.Div(
							h.Id("workspace-name-form-container"),
							settings.WorkspaceNameForm(workspace.Name, "", false),
						),
					),
				),

				// Invite Link Section
				h.Div(
					h.Class("card bg-base-100 shadow-sm mb-6"),
					h.Div(
						h.Class("card-body"),
						h.H2(
							h.Class("card-title"),
							h.Text("Invite Link"),
						),
						h.Div(
							h.Id("invite-link-container"),
							settings.InviteLinkSection(inviteLink),
						),
					),
				),

				// Members Section
				h.Div(
					h.Class("card bg-base-100 shadow-sm"),
					h.Div(
						h.Class("card-body"),
						h.H2(
							h.Class("card-title"),
							h.Text("Members"),
						),
						h.Div(
							h.Id("members-container"),
							settings.MembersSection(users, user.ID),
						),
					),
				),
			),
		),
	)
}
