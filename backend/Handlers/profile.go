package handlers

import (
	models "backend-API/Models"
	util "backend-API/Utils"
	"database/sql"
	"fmt"
	"net/http"
)

// ProfileHandler: returns an HTTP handler function that serves the profile endpoint.
// Either returns user stats and recent matches, or the user's friends list.

// @param db *sql.DB: Database connection pool
// @return http.HandlerFunc: HTTP handler function for profile endpoint
func ProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.PathValue("friends") != "" {
				getFriends(w, r, db)
			} else {
				getProfile(w, r, db)
			}

		default:
			util.LogInfo(fmt.Sprintf("Profile: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}

	}
}

// Gets the friends list for a user from the database and writes them as JSON to the response.
func getFriends(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	username := r.PathValue("username")
	if username == "" {
		util.LogInfo("Profile: missing username in path")
		util.WriteJSONError(w, "username is required", http.StatusBadRequest)
		return
	}

	query := `
		SELECT u.username, COALESCE(u.display_name, u.username) as display_name
		FROM friends f
		JOIN users u ON f.friendname = u.username
		WHERE f.username = $1
		ORDER BY u.display_name 
	`

	rows, err := db.Query(query, username)
	if err != nil {
		util.LogError(err, fmt.Sprintf("Profile: error fetching friends for user %s", username))
		util.WriteJSONError(w, "failed to fetch friends", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var friends []map[string]string
	for rows.Next() {
		var friendUsername, displayName string
		err := rows.Scan(&friendUsername, &displayName)
		if err != nil {
			util.LogError(err, fmt.Sprintf("Profile: error scanning friend for user %s", username))
			util.WriteJSONError(w, "failed to process friends data", http.StatusInternalServerError)
			return
		}
		friends = append(friends, map[string]string{
			"username":     friendUsername,
			"display_name": displayName,
		})
	}

	if err = rows.Err(); err != nil {
		util.LogError(err, fmt.Sprintf("Profile: error iterating friends for user %s", username))
		util.WriteJSONError(w, "failed to retrieve friends", http.StatusInternalServerError)
		return
	}

	// Return empty array if no friends found
	if friends == nil {
		friends = []map[string]string{}
	}

	util.WriteJSONResponse(w, map[string]interface{}{
		"username": username,
		"friends":  friends,
	}, http.StatusOK)
}

// Gets the stats for a user from the database and writes them as JSON to the response.
// Then also returns the last 10 matches played by the user in the json response.
func getProfile(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	username := r.PathValue("username")
	if username == "" {
		util.LogInfo("Profile: missing username in path")
		util.WriteJSONError(w, "username is required", http.StatusBadRequest)
		return
	}

	stats, err := getUserStats(db, username)
	if err != nil {
		if err == sql.ErrNoRows {
			util.LogError(err, fmt.Sprintf("Profile: user not found: %s", username))
			util.WriteJSONError(w, "user not found", http.StatusNotFound)
			return
		}
		util.LogError(err, fmt.Sprintf("Profile: error fetching stats for user %s", username))
		util.WriteJSONError(w, "failed to fetch user stats", http.StatusInternalServerError)
		return
	}

	matches, err := getMatches(db, username)
	if err != nil {
		util.LogError(err, fmt.Sprintf("Profile: error fetching matches for user %s", username))
		util.WriteJSONError(w, "failed to fetch user matches", http.StatusInternalServerError)
		return
	}

	profile := models.Profile{
		Stats:   *stats,
		Matches: matches,
	}

	util.WriteJSONResponse(w, profile, http.StatusOK)
}

// Gets the last 10 matches the user played from the database, and returns them as a slice of Match structs.
func getMatches(db *sql.DB, username string) ([]models.Match, error) {
	query := `
		SELECT 
			u1.username as username1,
			u2.username as username2,
			COALESCE(u1.display_name, u1.username) as display_name1,
			COALESCE(u2.display_name, u2.username) as display_name2,
			m.game_mode,
			m.winner_id,
			u_current.id as current_user_id,
			m.date_added
		FROM matches m
		JOIN users u1 ON m.player1_id = u1.id
		JOIN users u2 ON m.player2_id = u2.id
		JOIN users u_current ON u_current.username = $1
		WHERE u1.username = $1 OR u2.username = $1
		ORDER BY m.date_added DESC
		LIMIT 10
	`

	rows, err := db.Query(query, username)
	if err != nil {
		return []models.Match{}, err
	}
	defer rows.Close()

	var matches []models.Match
	for rows.Next() {
		var (
			username1     string
			username2     string
			displayName1  string
			displayName2  string
			gameMode      string
			winnerID      sql.NullInt64
			currentUserID int64
			dateAdded     string
		)

		err := rows.Scan(&username1, &username2, &displayName1, &displayName2, &gameMode, &winnerID, &currentUserID, &dateAdded)
		if err != nil {
			return []models.Match{}, err
		}

		// Determine if current user is player1 or player2
		isPlayer1 := username1 == username

		var match models.Match
		if isPlayer1 {
			match.DisplayName1 = displayName1
			match.DisplayName2 = displayName2
		} else {
			match.DisplayName1 = displayName2
			match.DisplayName2 = displayName1
		}

		match.GameMode = gameMode

		// Determine result
		if !winnerID.Valid {
			match.Result = "draw"
		} else if (isPlayer1 && winnerID.Int64 == currentUserID) || (!isPlayer1 && winnerID.Int64 == currentUserID) {
			match.Result = "win"
		} else {
			match.Result = "loss"
		}

		match.Date = dateAdded

		matches = append(matches, match)
	}

	if err = rows.Err(); err != nil {
		return []models.Match{}, err
	}

	return matches, nil
}

// Gets the stats for a user from the database.
func getUserStats(db *sql.DB, username string) (*models.Stats, error) {
	stats := &models.Stats{}

	// Query for games played (total number of scores)
	err := db.QueryRow(`
		SELECT COUNT(*) 
		FROM scores 
		WHERE username = $1
	`, username).Scan(&stats.GamesPlayed)
	if err != nil {
		return &models.Stats{}, err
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
		return &models.Stats{}, err
	}

	// Query for total wins
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM matches m
		JOIN users u ON m.winner_id = u.id
		WHERE u.username = $1
	`, username).Scan(&stats.TotalWins)
	if err != nil {
		return &models.Stats{}, err
	}

	// Query for total losses (matches where user participated but didn't win)
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM matches m
		JOIN users u ON (m.player1_id = u.id OR m.player2_id = u.id)
		WHERE u.username = $1
		AND m.winner_id IS NOT NULL
		AND m.winner_id != u.id
	`, username).Scan(&stats.TotalLosses)
	if err != nil {
		return &models.Stats{}, err
	}

	return stats, nil
}
