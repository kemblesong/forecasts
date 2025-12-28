package pages

import (
	c "github.com/kemblesong/forecasts/components"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

func Index(ctx *h.RequestContext) *h.Page {
	locator := ctx.ServiceLocator()
	authService := htmgoservice.Get[service.AuthService](locator)
	questionService := htmgoservice.Get[service.QuestionService](locator)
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

	// Fetch questions for dashboard
	liveQuestions, err := questionService.ListLiveQuestions(ctx.Request.Context(), user.WorkspaceID)
	if err != nil {
		liveQuestions = []service.QuestionWithPrice{}
	}

	resolvedQuestions, err := questionService.ListResolvedQuestions(ctx.Request.Context(), user.WorkspaceID, 10)
	if err != nil {
		resolvedQuestions = []service.ResolvedQuestionWithPrice{}
	}

	return h.NewPage(
		RootPage(
			PageWithNavbar(user,
				h.Div(
				h.Class("container mx-auto p-4"),
				// Welcome header
				h.Div(
					h.Class("mb-8"),
					h.H1(
						h.Class("text-3xl font-bold"),
						h.TextF("Welcome, %s!", user.Name),
					),
					h.P(
						h.Class("text-base-content/70 mt-2"),
						h.Text("Your prediction market dashboard"),
					),
				),
				// Live Questions Section
				c.QuestionSection(
					"Live Questions",
					liveQuestions,
					"No live questions yet. Create one to get started!",
				),
				// Resolved Questions Section
				c.ResolvedQuestionSection(
					"Recently Resolved",
					resolvedQuestions,
					"No resolved questions yet.",
				),
			),
			),
		),
	)
}
