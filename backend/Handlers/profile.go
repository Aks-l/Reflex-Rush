package handlers

import (
	models "backend-API/Models"
	"database/sql"
	"encoding/json"
	"fmt"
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

// Gets the stats for a user from the database and writes them as JSON to the response.
// Then also returns the last 10 matches played by the user in the json response.
func getProfile(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	username := r.PathValue("username")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	// Check if user exists
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", username).Scan(&exists)
	if err != nil {
		log.Printf("Error checking if user exists %s: %v", username, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	stats, err := getUserStats(db, username)
	if err != nil {
		log.Printf("Error fetching stats for user %s: %v", username, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	matches, err := getMatches(db, username)
	if err != nil {
		log.Printf("Error fetching matches for user %s: %v", username, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	profile := models.Profile{
		Stats:   *stats,
		Matches: matches,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(profile); err != nil {
		log.Printf("Error encoding profile response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// Gets the last 10 matches the user played from the database, and returns them as a slice of Match structs
//
// Params:
//  - db: database connection
//  - username: the username of the user whose matches to fetch
func getMatches(db *sql.DB, username string) ([]models.Match, error) {
	query := `
		SELECT 
			m.player1_username as username1,
			m.player2_username as username2,
			COALESCE(u1.display_name, m.player1_username) as display_name1,
			COALESCE(u2.display_name, m.player2_username) as display_name2,
			COALESCE(s1.value, 0) as score1,
			COALESCE(s2.value, 0) as score2,
			m.winner_username,
			$1 as current_username,
			m.date_added
		FROM matches m
		LEFT JOIN users u1 ON m.player1_username = u1.username
		LEFT JOIN users u2 ON m.player2_username = u2.username
		LEFT JOIN scores s1 ON s1.username = m.player1_username 
			AND s1.mode = 'multiplayer' 
			AND s1.recorded_at >= m.date_added 
			AND s1.recorded_at < m.date_added + INTERVAL '1 hour'
		LEFT JOIN scores s2 ON s2.username = m.player2_username 
			AND s2.mode = 'multiplayer' 
			AND s2.recorded_at >= m.date_added 
			AND s2.recorded_at < m.date_added + INTERVAL '1 hour'
		WHERE m.player1_username = $1 OR m.player2_username = $1
		ORDER BY m.date_added DESC
		LIMIT 10
	`

	rows, err := db.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []models.Match
	for rows.Next() {
		var (
			username1       string
			username2       string
			displayName1    string
			displayName2    string
			score1          float64
			score2          float64
			winnerUsername  sql.NullString
			currentUsername string
			dateAdded       string
		)

		err := rows.Scan(&username1, &username2, &displayName1, &displayName2, &score1, &score2, &winnerUsername, &currentUsername, &dateAdded)
		if err != nil {
			return nil, err
		}

		// Determine if current user is player1 or player2
		isPlayer1 := username1 == currentUsername

		var match models.Match
		if isPlayer1 {
			match.DisplayName1 = displayName1
			match.DisplayName2 = displayName2
			match.Score1 = formatScore(score1)
			match.Score2 = formatScore(score2)
		} else {
			match.DisplayName1 = displayName2
			match.DisplayName2 = displayName1
			match.Score1 = formatScore(score2)
			match.Score2 = formatScore(score1)
		}

		// Determine result
		if !winnerUsername.Valid || winnerUsername.String == "" {
			match.Result = "draw"
		} else if winnerUsername.String == currentUsername {
			match.Result = "win"
		} else {
			match.Result = "loss"
		}

		match.Date = dateAdded

		matches = append(matches, match)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

// Formats a float64 score to a string with two decimal places
//
// Params:
//  - score: the score to format
func formatScore(score float64) string {
	return fmt.Sprintf("%.2f", score)
}

// Gets the stats for a user from the database
//
// Params:
//  - db: database connection
//  - username: the username of the user whose stats to fetch
//
// Possible errors:
//  - sql.ErrNoRows: if the user has no stats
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
		WHERE m.winner_username = $1
	`, username).Scan(&stats.TotalWins)
	if err != nil {
		return nil, err
	}

	// Query for total losses (matches where user participated but didn't win)
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM matches m
		WHERE (m.player1_username = $1 OR m.player2_username = $1)
		AND m.winner_username IS NOT NULL
		AND m.winner_username != ''
		AND m.winner_username != $1
	`, username).Scan(&stats.TotalLosses)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
