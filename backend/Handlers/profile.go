package handlers

import (
	models "backend-API/Models"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

// ProfileHandler: returns an HTTP handler function that serves the profile endpoint.
func ProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {
		case http.MethodGet:
			getProfile(w, r, db)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			log.Printf("Profile: method not allowed: %s", r.Method)
		}

	}
}

func getProfile(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	username := r.PathValue("username")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	stats, err := getUserStats(db, username)
	if err != nil {
		log.Printf("Error fetching stats for user %s: %v", username, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("Error encoding stats response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func getUserStats(db *sql.DB, username string) (*models.Stats, error) {
	stats := &models.Stats{}

	// Query for games played (total number of scores)
	err := db.QueryRow(`
		SELECT COUNT(*) 
		FROM scores 
		WHERE username = $1
	`, username).Scan(&stats.GamesPlayed)
	if err != nil {
		return nil, err
	}

	// Query for total score, average score, and mode-specific scores
	err = db.QueryRow(`
		SELECT 
			COALESCE(MAX(value), 0) as top_score,
			COALESCE(AVG(value), 0) as average_score,
			COALESCE(MAX(CASE WHEN mode = 'multiplayer' THEN value ELSE 0 END), 0) as multiplayer_score,
			COALESCE(MAX(CASE WHEN mode = 'singleplayer' THEN value ELSE 0 END), 0) as singleplayer_score,
			COALESCE(MAX(CASE WHEN mode = 'custom' THEN value ELSE 0 END), 0) as custom_score
		FROM scores 
		WHERE username = $1
	`, username).Scan(
		&stats.TopScore,
		&stats.AverageScore,
		&stats.MultiplayerScore,
		&stats.SingleplayerScore,
		&stats.CustomScore,
	)
	if err != nil {
		return nil, err
	}

	// Query for total wins
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM matches m
		JOIN users u ON m.winner_id = u.id
		WHERE u.username = $1
	`, username).Scan(&stats.TotalWins)
	if err != nil {
		return nil, err
	}

	// Query for total losses (matches where user participated but didn't win)
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM matches m
		JOIN users u1 ON m.player1_id = u1.id
		JOIN users u2 ON m.player2_id = u2.id
		WHERE (u1.username = $1 OR u2.username = $1)
		AND COALESCE(m.winner_id, 0) != u1.id
		AND COALESCE(m.winner_id, 0) != u2.id
		AND m.winner_id IS NOT NULL
	`, username).Scan(&stats.TotalLosses)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
