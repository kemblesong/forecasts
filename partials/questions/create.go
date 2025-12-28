package questions

import (
	"strings"
	"time"

	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

// CreateQuestionForm renders the question creation form
func CreateQuestionForm(title, description, deadline, errorMsg string) *h.Element {
	return h.Form(
		h.Class("space-y-4"),
		h.Post(h.GetPartialPath(SubmitCreateQuestion)),
		h.HxTarget("#create-question-form-container"),
		h.Attribute("hx-swap", "outerHTML"),

		h.If(errorMsg != "",
			c.AlertError(errorMsg),
		),

		c.FormField("Question Title", "title",
			c.WithPlaceholder("Will we ship Feature X by March 1?"),
			c.WithValue(title),
			c.WithRequired(),
		),

		c.TextAreaField("Description", "description",
			c.WithPlaceholder("Include resolution criteria - how will we determine YES or NO?"),
			c.WithValue(description),
			c.WithRequired(),
		),

		c.FormField("Resolution Deadline", "resolution_deadline",
			c.WithInputType("datetime-local"),
			c.WithValue(deadline),
			c.WithRequired(),
		),

		h.Div(
			h.Class("flex gap-2 pt-4"),
			h.A(
				h.Href("/"),
				h.Class("btn btn-ghost"),
				h.Text("Cancel"),
			),
			c.ButtonPrimary("Create Question",
				c.WithType("submit"),
			),
		),
	)
}

// SubmitCreateQuestion handles form submission
func SubmitCreateQuestion(ctx *h.RequestContext) *h.Partial {
	if !ctx.IsHttpPost() {
		return nil
	}

	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	questionService := htmgoservice.Get[service.QuestionService](locator)
	cfg := htmgoservice.Get[service.AppConfig](locator)

	// Authenticate user
	cookie, err := ctx.Request.Cookie(cfg.CookieName)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	user, err := authService.ValidateSession(ctx.Request.Context(), cookie.Value)
	if err != nil {
		return h.RedirectPartial("/login")
	}

	// Get form values
	title := strings.TrimSpace(ctx.FormValue("title"))
	description := strings.TrimSpace(ctx.FormValue("description"))
	deadlineStr := ctx.FormValue("resolution_deadline")

	// Parse deadline
	deadline, err := time.Parse("2006-01-02T15:04", deadlineStr)
	if err != nil {
		return renderFormError(ctx, title, description, deadlineStr, "Invalid deadline format")
	}

	// Create question
	_, err = questionService.CreateQuestion(
		ctx.Request.Context(),
		user.WorkspaceID,
		user.ID,
		title,
		description,
		deadline,
	)
	if err != nil {
		return renderFormError(ctx, title, description, deadlineStr, err.Error())
	}

	// Redirect to home on success
	return h.RedirectPartial("/")
}

func renderFormError(ctx *h.RequestContext, title, desc, deadline, errMsg string) *h.Partial {
	return h.SwapManyPartial(ctx,
		h.Div(
			h.Id("create-question-form-container"),
			CreateQuestionForm(title, desc, deadline, errMsg),
		),
	)
}
