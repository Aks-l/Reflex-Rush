package handlers

import (
	globals "backend-API/Globals"
	models "backend-API/Models"
	util "backend-API/Utils"

	"database/sql"
	"fmt"
	"net/http"
	"strings"
)

// ProfileHandler: returns an HTTP handler function that serves the profile endpoint.
// Either returns user stats and recent matches, or the user's friends list.
//
//	@Summary Get user profile or friends list
//	@Description Retrieves user profile with stats and match history, or friends list based on path
//	@Tags profile
//	@Produce json
//	@Param username path string true "Username"
//	@Success 200 {object} models.Profile "User profile with stats and matches"
//	@Success 200 {object} map[string]interface{} "Friends list with username and friends array"
//	@Failure 400 {object} map[string]interface{} "Missing username"
//	@Failure 404 {object} map[string]interface{} "User not found"
//	@Failure 405 {object} map[string]interface{} "Method not allowed"
//	@Failure 500 {object} map[string]interface{} "Internal server error"
//	@Router /profile/{username} [get]
//	@Router /profile/{username}/friends [get]
func ProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			// Check if path ends with /friends
			if strings.HasSuffix(r.URL.Path, "/friends") {
				getFriends(w, r, db)
				return
			}
			getProfile(w, r, db)

		default:
			util.LogInfo(fmt.Sprintf("Profile: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}

	}
}

// Gets the friends list for a user from the database and writes them as JSON to the response.
//
// Possible errors:
//   - Failed to fetch friends
//   - Failed to process friends data
//   - Failed to iterate over friends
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
//
// Possible errors:
//   - Missing username
//   - User not found
//   - Failed to fetch user stats
//   - Failed to fetch user matches
func getProfile(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	username := r.PathValue("username")
	if username == "" {
		util.LogInfo("Profile: missing username in path")
		util.WriteJSONError(w, "username is required", http.StatusBadRequest)
		return
	}

	// Check if user exists
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", username).Scan(&exists)
	if err != nil {
		util.LogError(err, fmt.Sprintf("Error checking if user exists %s", username))
		util.WriteJSONError(w, "internal server error", http.StatusNotFound)
		return
	}

	if !exists {
		util.WriteJSONError(w, "failed to find user", http.StatusNotFound)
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

// Gets the last N matches the user played from the database, and returns them as a slice of Match structs.
//
// Possible errors:
//   - Failed to fetch matches
func getMatches(db *sql.DB, username string) ([]models.Match, error) {
	query := fmt.Sprintf(`
		SELECT 
			u1.username as username1,
			u2.username as username2,
			COALESCE(u1.display_name, u1.username) as display_name1,
			COALESCE(u2.display_name, u2.username) as display_name2,
			m.game_mode,
			m.winner_username,
			m.date_added
		FROM matches m
		JOIN users u1 ON m.player1_username = u1.username
		JOIN users u2 ON m.player2_username = u2.username
		WHERE u1.username = $1 OR u2.username = $1
		ORDER BY m.date_added DESC
		LIMIT %d
	`, globals.ProfileMatchHistoryLimit)

	rows, err := db.Query(query, username)
	if err != nil {
		return []models.Match{}, err
	}
	defer rows.Close()

	var matches []models.Match
	for rows.Next() {
		var (
			username1      string
			username2      string
			displayName1   string
			displayName2   string
			gameMode       string
			winnerUsername sql.NullString
			dateAdded      string
		)

		err := rows.Scan(&username1, &username2, &displayName1, &displayName2, &gameMode, &winnerUsername, &dateAdded)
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
		var result = globals.NewMatchResult()
		if !winnerUsername.Valid || winnerUsername.String == "" {
			match.Result = result.UNDECIDED
		} else if winnerUsername.String == username {
			match.Result = result.WIN
		} else {
			match.Result = result.LOSS
		}

		match.Date = dateAdded

		matches = append(matches, match)
	}

	if err = rows.Err(); err != nil {
		return []models.Match{}, err
	}

	if matches == nil {
		matches = []models.Match{}
	}
	return matches, nil
}

// Formats a float64 score to a string with two decimal places
//
// Params:
//   - score: the score to format
func formatScore(score float64) string {
	return fmt.Sprintf("%.2f", score)
}

// Gets the stats for a user from the database
//
// Params:
//   - db: database connection
//   - username: the username of the user whose stats to fetch
//
// Possible errors:
//   - sql.ErrNoRows: if the user has no stats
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
		WHERE m.winner_username = $1
	`, username).Scan(&stats.TotalWins)
	if err != nil {
		return &models.Stats{}, err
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
		return &models.Stats{}, err
	}

	return stats, nil
}
