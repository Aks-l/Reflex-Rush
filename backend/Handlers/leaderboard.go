package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	globals "backend-API/Globals"
	models "backend-API/Models"
	util "backend-API/Utils"
)

// Params for leaderboard

// LeaderboardHandler: returns an HTTP handler function that serves the leaderboard endpoint.
// It handles GET requests, parses query parameters using ParseLeaderboardParams,
// queries the database for leaderboard entries using GetLeaderboard,
// and writes a JSON response with the results or an appropriate error.
//
// @Summary Get leaderboard entries
// @Description Retrieves leaderboard entries for a specific game mode and time period with pagination support. Can filter by friends if username is provided. Cursor represents the offset (number of entries to skip).
// @Tags leaderboard
// @Produce json
// @Param period path string true "Time period" Enums(dailyscores, monthlyscores, yearlyscores)
// @Param mode query string true "Game mode" Enums(singleplayer, multiplayer, custom)
// @Param username query string false "Username to filter friends leaderboard"
// @Param cursor query int false "Pagination offset (number of entries to skip, e.g., 20 skips first 20 entries)"
// @Param limit query int false "Maximum number of entries to return (default: 20, max: 100)"
// @Success 200 {array} models.LeaderboardEntry "List of leaderboard entries"
// @Success 200 {object} map[string]interface{} "No data found message"
// @Failure 400 {object} map[string]interface{} "Invalid parameters"
// @Failure 405 {object} map[string]interface{} "Method not allowed"
// @Failure 500 {object} map[string]interface{} "Database query failed"
// @Router /leaderboard/{period} [get]
// @Router /leaderboard [get]
func LeaderboardHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			util.LogInfo(fmt.Sprintf("Leaderboard: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse query parameters
		params, err := parseLeaderboardParams(r)
		if err != nil {
			util.WriteJSONError(w, err.Error(), http.StatusBadRequest)
			log.Println("param parse error:", err)
			return
		}

		// Query database
		results, err := getLeaderboard(db, params.Period, params.Mode, params.Limit, params.Cursor, params.Username)
		if err != nil {
			util.WriteJSONError(w, "db query failed", http.StatusInternalServerError)
			log.Println("db error:", err)
			return
		}

		if len(results) == 0 {
			util.WriteJSONResponse(w, map[string]interface{}{"error": "no data found here"}, http.StatusOK)
			return
		}

		util.WriteJSONResponse(w, results, http.StatusOK)
	}
}

// ParseLeaderboardParams: parses and validates the query parameters for the leaderboard endpoint.
// It reads "mode", "period", "cursor", and optional "limit" from the request URL query.
// Returns a LeaderboardParams struct if all goes well
// Possible errors:
//   - invalid cursor
//   - invalid mode
//   - invalid period
func parseLeaderboardParams(r *http.Request) (*models.LeaderboardParams, error) {
	table := r.PathValue("period")
	mode := r.URL.Query().Get("mode")
	username := r.URL.Query().Get("username")
	cursorStr := r.URL.Query().Get("cursor")
	var cursorVal sql.NullInt64

	if cursorStr != "" {
		if c, err := strconv.ParseInt(cursorStr, 10, 64); err == nil {
			cursorVal = sql.NullInt64{Int64: c, Valid: true}
		} else {
			return nil, fmt.Errorf("invalid cursor")
		}
	} else {
		// no cursor provided, treat as NULL
		cursorVal = sql.NullInt64{Valid: false}
	}

	limit := globals.LeaderboardDefaultLimit

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if limit > globals.LeaderboardMaxLimit || limit < 0 {
		limit = globals.LeaderboardMaxLimit
	}

	validModes := map[string]bool{"singleplayer": true, "multiplayer": true, "custom": true}
	if !validModes[mode] {
		return nil, fmt.Errorf("invalid mode : %s", mode)
	}

	validTables := map[string]string{
		"dailyscores":   "dailyscores",
		"monthlyscores": "monthlyscores",
		"yearlyscores":  "yearlyscores",
	}

	table, ok := validTables[table]
	if !ok {
		return nil, fmt.Errorf("invalid period")
	}

	return &models.LeaderboardParams{
		Mode:     mode,
		Period:   table,
		Cursor:   cursorVal,
		Limit:    limit,
		Username: username,
	}, nil
}

// BuildLeaderboardQuery: generates SQL query string for the leaderboard
//
// Possible errors:
//   - invalid join type
func buildLeaderboardQuery(joinType string, is_friends bool) (string, error) {
	switch is_friends {
	case true:
		// Join with "friends" table and period table
		return fmt.Sprintf(`
				SELECT COALESCE(u.display_name, s.username) as display_name, s.value, s.mode, u.country_code
				FROM scores s
				JOIN %s p ON s.id = p.score_id        
				JOIN friends f ON f.friendname = s.username     
				JOIN users u ON u.username = s.username
				WHERE f.username = $1                           
				AND s.mode = $2
				ORDER BY s.value DESC
				LIMIT $3
				OFFSET $4;
			`, joinType), nil
	case false:
		// Join with "period" table
		return fmt.Sprintf(`
			SELECT COALESCE(u.display_name, s.username) as display_name, s.value, s.mode, u.country_code
			FROM scores s
			JOIN %s p ON s.id = p.score_id
			JOIN users u ON u.username = s.username
			WHERE s.mode = $1
			ORDER BY s.value DESC
			LIMIT $2
			OFFSET $3;
		`, joinType), nil
	default:
		return "", fmt.Errorf("invalid join type")
	}
}

// getLeaderboard retrieves leaderboard entries from the database for a given period and mode.
//
// Parameters:
//   - db: a pointer to the sql.DB database connection.
//   - tabletype: the name of the table a join operation will be performed with to get the leaderboard contents.
//   - mode: the game mode to filter by (e.g., "singleplayer" or "multiplayer").
//   - limit: the maximum number of leaderboard entries to return.
//   - cursor: an optional sql.NullInt64 representing the offset for pagination.
//     If Valid is false, offset is 0; otherwise, entries are skipped up to the cursor value.
//   - username: the username of the player whose friends' leaderboard is to be retrieved (used when filtering by friends).
//
// Behavior:
//   - Builds a SQL query joining the scores table with the period-specific table.
//   - Filters entries by mode.
//   - Orders results by score descending.
//   - Uses OFFSET to skip entries based on cursor value for pagination.
//   - Limits the number of results to the specified limit.
//   - Scans each row into a LeaderboardEntry struct and returns a slice of entries.
//
// Returns:
//   - A slice of models.LeaderboardEntry representing the leaderboard entries.
//   - An error if the query or row scanning fails.
func getLeaderboard(db *sql.DB, tabletype string, mode string, limit int, cursor sql.NullInt64, username string) ([]models.LeaderboardEntry, error) {
	var query string
	var err error
	var rows *sql.Rows

	offset := int64(0)
	if cursor.Valid {
		offset = cursor.Int64
	}

	if username != "" {
		query, err = buildLeaderboardQuery(tabletype, true)
		if err != nil {
			return []models.LeaderboardEntry{}, fmt.Errorf("build query failed: %w", err)
		}
		rows, err = db.Query(query, username, mode, limit, offset)
		if err != nil {
			return []models.LeaderboardEntry{}, fmt.Errorf("query failed: %w", err)
		}

	} else if (tabletype == "dailyscores") || (tabletype == "monthlyscores") || (tabletype == "yearlyscores") {
		query, err = buildLeaderboardQuery(tabletype, false)
		if err != nil {
			return []models.LeaderboardEntry{}, fmt.Errorf("build query failed: %w", err)
		}
		rows, err = db.Query(query, mode, limit, offset)
		if err != nil {
			return []models.LeaderboardEntry{}, fmt.Errorf("query failed: %w", err)
		}
	} else {
		return []models.LeaderboardEntry{}, fmt.Errorf("No valid query available")
	}

	defer rows.Close()

	var results []models.LeaderboardEntry
	for rows.Next() {
		var entry models.LeaderboardEntry
		if err := rows.Scan(&entry.Displayname, &entry.Score, &entry.Mode, &entry.CountryCode); err != nil {
			return []models.LeaderboardEntry{}, fmt.Errorf("scan failed: %w", err)
		}
		results = append(results, entry)
	}

	// Check for any errors encountered during iteration
	if err = rows.Err(); err != nil {
		return []models.LeaderboardEntry{}, fmt.Errorf("row iteration failed: %w", err)
	}

	return results, nil
}
