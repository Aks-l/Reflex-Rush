package main

import (
	"log"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	database "backend-API/Database"
	handlers "backend-API/Handlers"
	_ "backend-API/docs"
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
	mux.HandleFunc("/health", handlers.Health())
	mux.HandleFunc("/db/health", handlers.DBPing(db))

	// Swagger documentation
	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// User routes
	mux.HandleFunc("/users/count", handlers.CountUsers(db))
	mux.HandleFunc("/users", handlers.UserHandler(db))

	// Matchmaking routes
	mux.HandleFunc("/ws/match", handlers.MatchWS(db))

	mux.HandleFunc("/leaderboard", handlers.LeaderboardHandler(db))
	mux.HandleFunc("/leaderboard/", handlers.LeaderboardHandler(db))
	mux.HandleFunc("/scores/", handlers.ScoreHandler(db))
	mux.HandleFunc("/scores/{id}/", handlers.ScoreHandler(db))
	log.Println("Server listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
