package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kemblesong/forecasts/internal/config"
	"github.com/kemblesong/forecasts/internal/db"
	"github.com/kemblesong/forecasts/internal/handler"
	"github.com/kemblesong/forecasts/internal/repository"
	"github.com/kemblesong/forecasts/internal/service"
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

	// Initialize services
	queries := repository.New(pool)
	authService := service.NewAuthService(queries, cfg.SessionDuration)
	workspaceService := service.NewWorkspaceService(pool, queries, authService)
	questionService := service.NewQuestionService(queries)
	tradeService := service.NewTradeService(pool, queries)
	resolutionService := service.NewResolutionService(pool, queries)

	appConfig := &service.AppConfig{
		CookieName:      cfg.CookieName,
		CookieSecure:    cfg.CookieSecure,
		SessionDuration: cfg.SessionDuration,
	}

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService, cfg.CookieName)
	pageHandler := handler.NewPageHandler(authService, workspaceService, questionService, resolutionService, queries, appConfig)
	authPartialHandler := handler.NewAuthPartialHandler(authService, workspaceService, appConfig)
	tradePartialHandler := handler.NewTradePartialHandler(authService, tradeService, appConfig)
	settingsPartialHandler := handler.NewSettingsPartialHandler(authService, workspaceService, appConfig)
	questionPartialHandler := handler.NewQuestionPartialHandler(authService, questionService, appConfig)
	resolutionPartialHandler := handler.NewResolutionPartialHandler(authService, resolutionService, questionService, appConfig)

	// Create router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Serve static files
	fileServer(r, "/public", http.Dir("./assets/dist"))

	// Serve favicon.ico at root for legacy browsers
	r.Get("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./assets/dist/favicon.ico")
	})

	// Auth pages
	r.Get("/login", pageHandler.Login)
	r.Get("/signup", pageHandler.Signup)
	r.Get("/join", pageHandler.Join)
	r.Post("/logout", authHandler.Logout)

	// Dashboard
	r.Get("/", pageHandler.Index)

	// Settings pages
	r.Get("/settings", pageHandler.Settings)
	r.Get("/workspace/settings", pageHandler.WorkspaceSettings)

	// Leaderboard
	r.Get("/leaderboard", pageHandler.Leaderboard)

	// Question pages
	r.Get("/questions/new", pageHandler.NewQuestion)
	r.Get("/questions/{id}", pageHandler.ViewQuestion)
	r.Get("/my-questions", pageHandler.MyQuestions)

	// Auth partials
	r.Post("/partials/auth/login", authPartialHandler.SubmitLogin)
	r.Post("/partials/auth/signup", authPartialHandler.SubmitSignup)
	r.Post("/partials/auth/join", authPartialHandler.SubmitJoin)

	// Trade partials
	r.Get("/partials/trades/buy-modal", tradePartialHandler.BuyModal)
	r.Post("/partials/trades/preview", tradePartialHandler.TradePreview)
	r.Post("/partials/trades/submit", tradePartialHandler.SubmitTrade)
	r.Get("/partials/trades/sell-modal", tradePartialHandler.SellModal)
	r.Post("/partials/trades/sell-preview", tradePartialHandler.SellPreview)
	r.Post("/partials/trades/submit-sell", tradePartialHandler.SubmitSell)

	// Settings partials
	r.Post("/partials/settings/profile", settingsPartialHandler.SubmitProfile)
	r.Post("/partials/settings/password", settingsPartialHandler.SubmitPassword)
	r.Post("/partials/settings/workspace-name", settingsPartialHandler.SubmitWorkspaceName)
	r.Post("/partials/settings/regenerate-invite", settingsPartialHandler.SubmitRegenerateInviteCode)
	r.Post("/partials/settings/remove-member", settingsPartialHandler.SubmitRemoveMember)

	// Question partials
	r.Post("/partials/questions/create", questionPartialHandler.SubmitCreateQuestion)

	// Resolution partials
	r.Get("/partials/resolution/modal", resolutionPartialHandler.ResolveModal)
	r.Post("/partials/resolution/submit", resolutionPartialHandler.SubmitResolve)

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
