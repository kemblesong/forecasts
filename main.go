package main

import (
	"context"
	"log"

	"github.com/kemblesong/forecasts/__htmgo"
	"github.com/kemblesong/forecasts/internal/config"
	"github.com/kemblesong/forecasts/internal/db"
	"github.com/kemblesong/forecasts/internal/handler"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
	"github.com/maddalax/htmgo/framework/h"
	htmgoservice "github.com/maddalax/htmgo/framework/service"
)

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

	authHandler := handler.NewAuthHandler(authService, cfg.CookieName)
	authMiddleware := handler.NewAuthMiddleware(authService, cfg.CookieName)

	h.Start(h.AppOpts{
		ServiceLocator: locator,
		LiveReload:     cfg.Env == "development",
		Register: func(app *h.App) {
			// Register htmgo pages and partials
			__htmgo.Register(app.Router)

			// Logout handler
			app.Router.Post("/logout", authHandler.Logout)

			// Protected routes can be added here with authMiddleware.RequireAuth
			_ = authMiddleware // TODO: use for protected routes
		},
	})
}
