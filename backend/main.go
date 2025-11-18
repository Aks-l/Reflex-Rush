package main

import (
	"log"
	"net/http"

	database "backend-API/Database"
	handlers "backend-API/Handlers"
)

// @title Backend API
// @version 1.0
// @description API for backend service for the game "Reflex Rush"
// @termsOfService http://swagger.io/terms/

// @contact.name Gruppe 6 - Ninjareflex
// @contact.email nikolos@stud.ntnu.no

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https
func main() {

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

	// Health routes
	mux.HandleFunc("/v1/health", handlers.Health())
	mux.HandleFunc("/v1/db/health", handlers.DBPing(db))

	// API Documentation
	mux.HandleFunc("/v1/docs", handlers.ScalarHandler())
	// User routes
	mux.HandleFunc("/v1/users/count", handlers.CountUsers(db))
	mux.HandleFunc("/v1/users", handlers.UserHandler(db))

	// Matchmaking routes
	mux.HandleFunc("/v1/ws/match", handlers.WSMux(db))

	mux.HandleFunc("/v1/leaderboard/", handlers.LeaderboardHandler(db))
	mux.HandleFunc("/v1/leaderboard/{period}/", handlers.LeaderboardHandler(db))
	mux.HandleFunc("/v1/scores/", handlers.ScoreHandler(db))
	mux.HandleFunc("/v1/scores/{id}/", handlers.ScoreHandler(db))

	mux.HandleFunc("/v1/profile/{username}/", handlers.ProfileHandler(db))
	mux.HandleFunc("/v1/profile/{username}/{friends}/", handlers.ProfileHandler(db))
	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
