package settings

import (
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func uuidToString(id pgtype.UUID) string {
	return uuid.UUID(id.Bytes).String()
}

func MembersSection(users []repository.User, currentUserID pgtype.UUID) *h.Element {
	return h.Div(
		h.Class("space-y-4"),

		h.P(
			h.Class("text-sm text-base-content/70"),
			h.Text("Manage workspace members. Removing a member will delete their positions and trades."),
		),

		h.Div(
			h.Class("divide-y divide-base-200"),
			h.List(users, func(user repository.User, index int) *h.Element {
				isCurrentUser := user.ID == currentUserID
				initials := getInitials(user.Name)

				return h.Div(
					h.Class("flex items-center justify-between py-3"),
					h.Div(
						h.Class("flex items-center gap-3"),
						c.Avatar(initials),
						h.Div(
							h.Div(
								h.Class("font-medium"),
								h.Text(user.Name),
							),
							h.Div(
								h.Class("text-sm text-base-content/70"),
								h.Text(user.Email),
							),
						),
					),
					h.Div(
						h.Class("flex items-center gap-2"),
						h.If(user.Role == "owner",
							c.BadgePrimary("Owner"),
						),
						h.If(user.Role == "member",
							c.BadgeGhost("Member"),
						),
						h.If(!isCurrentUser,
							c.ButtonGhost("Remove",
								c.WithSize("sm"),
								c.WithClass("text-error"),
								c.WithAttrs(
									h.Attribute("onclick", "document.getElementById('remove-modal-"+uuidToString(user.ID)+"').showModal()"),
								),
							),
						),
					),
				)
			}),
		),

		h.List(users, func(user repository.User, index int) *h.Element {
			isCurrentUser := user.ID == currentUserID
			if isCurrentUser {
				return nil
			}
			return RemoveUserModal(user)
		}),
	)
}

func RemoveUserModal(user repository.User) *h.Element {
	modalID := "remove-modal-" + uuidToString(user.ID)

	confirmButton := h.Form(
		h.Post(h.GetPartialPath(SubmitRemoveUser)),
		h.HxTarget("#members-container"),
		h.Attribute("hx-swap", "outerHTML"),
		h.Input("hidden",
			h.Name("user_id"),
			h.Value(uuidToString(user.ID)),
		),
		c.ButtonError("Remove",
			c.WithType("submit"),
			c.WithAttrs(
				h.Attribute("onclick", "document.getElementById('"+modalID+"').close()"),
			),
		),
	)

	return c.ConfirmModal(
		modalID,
		"Remove "+user.Name+"?",
		"Are you sure you want to remove "+user.Name+" from this workspace? Their positions and trades will be deleted, and any questions they created will be reassigned to you.",
		confirmButton,
	)
}

func SubmitRemoveUser(ctx *h.RequestContext) *h.Partial {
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

	userIDStr := strings.TrimSpace(ctx.FormValue("user_id"))
	if userIDStr == "" {
		return membersSectionWithError(ctx, user, "User ID is required")
	}

	// Parse UUID
	var targetUserID pgtype.UUID
	err = targetUserID.Scan(userIDStr)
	if err != nil {
		return membersSectionWithError(ctx, user, "Invalid user ID")
	}

	err = workspaceService.RemoveUser(ctx.Request.Context(), user.WorkspaceID, user.ID, targetUserID)
	if err != nil {
		return membersSectionWithError(ctx, user, "Failed to remove user: "+err.Error())
	}

	// Get updated user list
	users, err := workspaceService.GetWorkspaceUsers(ctx.Request.Context(), user.WorkspaceID)
	if err != nil {
		return membersSectionWithError(ctx, user, "Failed to reload members")
	}

	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("members-container"),
			MembersSectionWithMessage(users, user.ID, "User removed successfully", true),
		),
	)
}

func MembersSectionWithMessage(users []repository.User, currentUserID pgtype.UUID, message string, isSuccess bool) *h.Element {
	return h.Div(
		h.Class("space-y-4"),

		h.If(message != "" && isSuccess,
			c.AlertSuccess(message),
		),
		h.If(message != "" && !isSuccess,
			c.AlertError(message),
		),

		h.P(
			h.Class("text-sm text-base-content/70"),
			h.Text("Manage workspace members. Removing a member will delete their positions and trades."),
		),

		h.Div(
			h.Class("divide-y divide-base-200"),
			h.List(users, func(user repository.User, index int) *h.Element {
				isCurrentUser := user.ID == currentUserID
				initials := getInitials(user.Name)

				return h.Div(
					h.Class("flex items-center justify-between py-3"),
					h.Div(
						h.Class("flex items-center gap-3"),
						c.Avatar(initials),
						h.Div(
							h.Div(
								h.Class("font-medium"),
								h.Text(user.Name),
							),
							h.Div(
								h.Class("text-sm text-base-content/70"),
								h.Text(user.Email),
							),
						),
					),
					h.Div(
						h.Class("flex items-center gap-2"),
						h.If(user.Role == "owner",
							c.BadgePrimary("Owner"),
						),
						h.If(user.Role == "member",
							c.BadgeGhost("Member"),
						),
						h.If(!isCurrentUser,
							c.ButtonGhost("Remove",
								c.WithSize("sm"),
								c.WithClass("text-error"),
								c.WithAttrs(
									h.Attribute("onclick", "document.getElementById('remove-modal-"+uuidToString(user.ID)+"').showModal()"),
								),
							),
						),
					),
				)
			}),
		),

		h.List(users, func(user repository.User, index int) *h.Element {
			isCurrentUser := user.ID == currentUserID
			if isCurrentUser {
				return nil
			}
			return RemoveUserModal(user)
		}),
	)
}

func membersSectionWithError(ctx *h.RequestContext, user *repository.User, message string) *h.Partial {
	locator := ctx.ServiceLocator()
	workspaceService := htmgoservice.Get[service.WorkspaceService](locator)

	users, _ := workspaceService.GetWorkspaceUsers(ctx.Request.Context(), user.WorkspaceID)
	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("members-container"),
			MembersSectionWithMessage(users, user.ID, message, false),
		),
	)
}

func getInitials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "?"
	}
	if len(parts) == 1 {
		if len(parts[0]) > 0 {
			return strings.ToUpper(string(parts[0][0]))
		}
		return "?"
	}
	return strings.ToUpper(string(parts[0][0])) + strings.ToUpper(string(parts[len(parts)-1][0]))
}
