package settings

import (
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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
						// Avatar with initials
						h.Div(
							h.Class("avatar placeholder"),
							h.Div(
								h.Class("bg-neutral text-neutral-content w-10 rounded-full"),
								h.Span(h.Text(initials)),
							),
						),
						// Name and email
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
						// Role badge
						h.If(user.Role == "owner",
							h.Span(
								h.Class("badge badge-primary"),
								h.Text("Owner"),
							),
						),
						h.If(user.Role == "member",
							h.Span(
								h.Class("badge badge-ghost"),
								h.Text("Member"),
							),
						),
						// Remove button (not for current user/owner)
						h.If(!isCurrentUser,
							h.Button(
								h.Type("button"),
								h.Class("btn btn-ghost btn-sm text-error"),
								h.Attribute("onclick", "document.getElementById('remove-modal-"+uuidToString(user.ID)+"').showModal()"),
								h.Text("Remove"),
							),
						),
					),
				)
			}),
		),

		// Modals for each user (except current user)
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

	return h.Dialog(
		h.Id(modalID),
		h.Class("modal"),
		h.Div(
			h.Class("modal-box"),
			h.H3(
				h.Class("font-bold text-lg"),
				h.Text("Remove "+user.Name+"?"),
			),
			h.P(
				h.Class("py-4"),
				h.Text("Are you sure you want to remove "+user.Name+" from this workspace? Their positions and trades will be deleted, and any questions they created will be reassigned to you."),
			),
			h.Div(
				h.Class("modal-action"),
				h.Form(
					h.Attribute("method", "dialog"),
					h.Button(
						h.Type("submit"),
						h.Class("btn"),
						h.Text("Cancel"),
					),
				),
				h.Form(
					h.Post(h.GetPartialPath(SubmitRemoveUser)),
					h.HxTarget("#members-container"),
					h.Attribute("hx-swap", "outerHTML"),
					h.Input("user_id",
						h.Type("hidden"),
						h.Name("user_id"),
						h.Value(uuidToString(user.ID)),
					),
					h.Button(
						h.Type("submit"),
						h.Class("btn btn-error"),
						h.Attribute("onclick", "document.getElementById('"+modalID+"').close()"),
						h.Text("Remove"),
					),
				),
			),
		),
		h.Form(
			h.Attribute("method", "dialog"),
			h.Class("modal-backdrop"),
			h.Button(h.Text("close")),
		),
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
	alertClass := "alert-error"
	if isSuccess {
		alertClass = "alert-success"
	}

	return h.Div(
		h.Class("space-y-4"),

		h.If(message != "",
			h.Div(
				h.Class("alert "+alertClass),
				h.Span(h.Text(message)),
			),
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
						h.Div(
							h.Class("avatar placeholder"),
							h.Div(
								h.Class("bg-neutral text-neutral-content w-10 rounded-full"),
								h.Span(h.Text(initials)),
							),
						),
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
							h.Span(
								h.Class("badge badge-primary"),
								h.Text("Owner"),
							),
						),
						h.If(user.Role == "member",
							h.Span(
								h.Class("badge badge-ghost"),
								h.Text("Member"),
							),
						),
						h.If(!isCurrentUser,
							h.Button(
								h.Type("button"),
								h.Class("btn btn-ghost btn-sm text-error"),
								h.Attribute("onclick", "document.getElementById('remove-modal-"+uuidToString(user.ID)+"').showModal()"),
								h.Text("Remove"),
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
