package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kemblesong/forecasts/__htmgo"
	"github.com/kemblesong/forecasts/internal/config"
	"github.com/kemblesong/forecasts/internal/db"
	"github.com/kemblesong/forecasts/internal/handler"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/kemblesong/forecasts/pages/questions"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

// fileServer serves static files from the given root directory at the given path.
func fileServer(r chi.Router, path string, root http.FileSystem) {
	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	queries := repository.New(pool)
	authService := service.NewAuthService(queries, cfg.SessionDuration)
	workspaceService := service.NewWorkspaceService(pool, queries, authService)
	questionService := service.NewQuestionService(queries)
	tradeService := service.NewTradeService(pool, queries)

	appConfig := &service.AppConfig{
		CookieName:      cfg.CookieName,
		CookieSecure:    cfg.CookieSecure,
		SessionDuration: cfg.SessionDuration,
	}

	locator := htmgoservice.NewLocator()

	htmgoservice.Set(locator, htmgoservice.Singleton, func() *service.AuthService {
		return authService
	})
	htmgoservice.Set(locator, htmgoservice.Singleton, func() *service.WorkspaceService {
		return workspaceService
	})
	htmgoservice.Set(locator, htmgoservice.Singleton, func() *service.AppConfig {
		return appConfig
	})
	htmgoservice.Set(locator, htmgoservice.Singleton, func() *service.QuestionService {
		return questionService
	})
	htmgoservice.Set(locator, htmgoservice.Singleton, func() *service.TradeService {
		return tradeService
	})
	htmgoservice.Set(locator, htmgoservice.Singleton, func() *repository.Queries {
		return queries
	})

	authHandler := handler.NewAuthHandler(authService, cfg.CookieName)
	authMiddleware := handler.NewAuthMiddleware(authService, cfg.CookieName)

	h.Start(h.AppOpts{
		ServiceLocator: locator,
		LiveReload:     cfg.Env == "development",
		Register: func(app *h.App) {
			// Serve static files from assets/dist at /public
			fileServer(app.Router, "/public", http.Dir("./assets/dist"))

			// Register htmgo pages and partials
			__htmgo.Register(app.Router)

			// Logout handler
			app.Router.Post("/logout", authHandler.Logout)

			// Question detail page (dynamic route)
			app.Router.Get("/questions/{id}", func(w http.ResponseWriter, r *http.Request) {
				cc := r.Context().Value(h.RequestContextKey).(*h.RequestContext)
				h.HtmlView(w, questions.View(cc))
			})

			// Protected routes can be added here with authMiddleware.RequireAuth
			_ = authMiddleware // TODO: use for protected routes
		},
	})
}
