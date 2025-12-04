package main

import (
	database "backend-API/Database"
	globals "backend-API/Globals"
	handlers "backend-API/Handlers"
	middleware "backend-API/middleware"
	"log"
	"net/http"
	"os"

	"authmodule/pkg/authmodule"
)

// @title Backend API
// @version 1.0
// @description API for backend service for the game "Reflex Rush"
// @termsOfService http://swagger.io/terms/

// @contact.name Gruppe 6 - Reflex Rush
// @contact.email nikolos@stud.ntnu.no

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https
func main() {
	v := globals.APIPrefix

	mux := http.NewServeMux()

	// open DB once and reuse
	dbCfg, err := database.LoadConfigFromFile("config/db.json")
	if err != nil {
		log.Fatalf("load db config: %v", err)
	}
	db := database.MustOpen(dbCfg)
	defer db.Close()

	// apply pool settings from JSON config
	database.ApplyPool(db, dbCfg)
	sessionStore := authmodule.NewInMemorySessionStore()
	refreshStore := authmodule.NewSQLRefreshTokenStore(db)
	userStore := &handlers.UserStore{DB: db}

	auth := &authmodule.AuthModule{
		Sessions:      sessionStore,
		RefreshTokens: refreshStore,
		Users:         userStore,
	}

	// Auth logging
	authmodule.Logger = log.New(os.Stdout, "[AUTH] ", log.LstdFlags)

	// Health routes
	mux.HandleFunc("/health", handlers.Health())
	mux.HandleFunc("/db/health", handlers.DBPing(db))
	mux.HandleFunc(v+"/health", handlers.Health())
	mux.HandleFunc(v+"/db/health", handlers.DBPing(db))

	// API Documentation
	mux.HandleFunc("/docs", handlers.ScalarHandler())
	mux.HandleFunc(v+"/docs", handlers.ScalarHandler())

	// Auth endpoints
	mux.HandleFunc(v+"/auth/login", auth.LoginHandler)
	mux.HandleFunc(v+"/auth/refresh", auth.RefreshHandler)
	mux.HandleFunc(v+"/auth/logout", auth.LogoutHandler)

	// Auth error handler for protected routes
	authErrorHandler := middleware.SimpleAuthErrorHandler{}

	// Public API routes (no auth required)
	mux.HandleFunc(v+"/users", func(w http.ResponseWriter, r *http.Request) {
		// POST (registration) is public, GET requires auth, DELETE/PUT/PATCH require admin
		switch r.Method {
		case http.MethodPost:
			handlers.UserHandler(db)(w, r)
		case http.MethodGet:
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler, handlers.UserHandler(db)).ServeHTTP(w, r)
		default:
			// DELETE, PUT, PATCH require admin
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler,
				middleware.AdminMiddleware(handlers.UserHandler(db))).ServeHTTP(w, r)
		}
	})

	mux.HandleFunc(v+"/users/count", handlers.CountUsers(db))
	mux.HandleFunc(v+"/leaderboard", handlers.LeaderboardHandler(db))
	mux.HandleFunc(v+"/leaderboard/", handlers.LeaderboardHandler(db))
	mux.HandleFunc(v+"/leaderboard/{period}/", handlers.LeaderboardHandler(db))
	mux.HandleFunc(v+"/profile/{username}/", handlers.ProfileHandler(db))
	mux.HandleFunc(v+"/profile/{username}/friends", handlers.ProfileHandler(db))

	// Protected API routes (auth required)
	// Score submission requires auth and ownership verification, PUT/DELETE require admin
	mux.HandleFunc(v+"/scores/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// POST requires auth + user must submit their own score
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler,
				middleware.VerifyUsernameOwnership(handlers.ScoreHandler(db))).ServeHTTP(w, r)
		} else if r.Method == http.MethodGet {
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler, handlers.ScoreHandler(db)).ServeHTTP(w, r)
		} else {
			// PUT, DELETE require admin
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler,
				middleware.AdminMiddleware(handlers.ScoreHandler(db))).ServeHTTP(w, r)
		}
	})

	mux.HandleFunc(v+"/scores/{id}/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler, handlers.ScoreHandler(db)).ServeHTTP(w, r)
		} else {
			// DELETE requires admin
			auth.AuthMiddlewareWithErrorHandler(authErrorHandler,
				middleware.AdminMiddleware(handlers.ScoreHandler(db))).ServeHTTP(w, r)
		}
	})

	// Matchmaking WebSocket route
	mux.Handle(v+"/ws/match", auth.AuthMiddlewareWithErrorHandler(authErrorHandler, http.HandlerFunc(handlers.WSMux(db))))

	// Ranked limits endpoint (auth required)
	mux.Handle(v+"/users/{username}/ranked-limits", auth.AuthMiddlewareWithErrorHandler(authErrorHandler, http.HandlerFunc(handlers.GetRankedLimits(db))))

	// Log all requests
	loggedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		middleware.LoggingMiddleware(mux.ServeHTTP)(w, r)
	})

	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", loggedHandler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
