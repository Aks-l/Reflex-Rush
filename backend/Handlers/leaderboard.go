package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	models "backend-API/Models"
	util "backend-API/Utils"
)

// Params for leaderboard
type LeaderboardParams struct {
	Mode     string
	Period   string
	Cursor   sql.NullInt64
	Username string
	Limit    int
}

// LeaderboardHandler: returns an HTTP handler function that serves the leaderboard endpoint.
// It handles GET requests, parses query parameters using ParseLeaderboardParams,
// queries the database for leaderboard entries using GetLeaderboard,
// and writes a JSON response with the results or an appropriate error.
//
// @Summary Get leaderboard entries
// @Description Retrieves leaderboard entries for a specific game mode and time period with pagination support
// @Tags leaderboard
// @Produce json
// @Param mode query string true "Game mode" Enums(singleplayer, multiplayer)
// @Param period query string true "Time period" Enums(dailyscores, monthlyscores, yearlyscores)
// @Param cursor query int false "Pagination cursor (score value to start after)"
// @Param limit query int false "Maximum number of entries to return (default: 20, max: 100)"
// @Success 200 {array} models.LeaderboardEntry "List of leaderboard entries"
// @Failure 400 {object} utilities.ErrorResponse "Invalid parameters"
// @Failure 405 {object} utilities.ErrorResponse "Method not allowed"
// @Failure 500 {object} utilities.ErrorResponse "Database query failed"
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

		util.WriteJSONResponse(w, results, http.StatusOK)
	}
}

// TODO: Make cursor select leaderboard rank rather than score or both?
// ParseLeaderboardParams: parses and validates the query parameters for the leaderboard endpoint.
// It reads "mode", "period", "cursor", and optional "limit" from the request URL query.
// Returns a LeaderboardParams struct if valid, or an error if any required parameter is missing or invalid.
func parseLeaderboardParams(r *http.Request) (*LeaderboardParams, error) {
	table := r.PathValue("period")
	mode := r.URL.Query().Get("mode")
	username := r.URL.Query().Get("username")
	cursorStr := r.URL.Query().Get("cursor")
	var cursorVal sql.NullInt64

	if cursorStr != "" {
		if c, err := strconv.ParseInt(cursorStr, 0, 64); err == nil {
			cursorVal = sql.NullInt64{Int64: c, Valid: true}
		} else {
			return nil, fmt.Errorf("invalid cursor")
		}
	} else {
		// no cursor provided, treat as NULL
		cursorVal = sql.NullInt64{Valid: false}
	}

	limit := 20 // incase limit is not set

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if limit > 100 || limit < 0 {
		limit = 100
	}

	if table != "friends" {
		validModes := map[string]bool{"singleplayer": true, "multiplayer": true, "custom": true}

		if !validModes[mode] {
			return nil, fmt.Errorf("invalid mode")
		}

	}
	validTables := map[string]string{
		"dailyscores":   "dailyscores",
		"monthlyscores": "monthlyscores",
		"yearlyscores":  "yearlyscores",
		"friends":       "friends",
	}

	table, ok := validTables[table]
	if !ok {
		return nil, fmt.Errorf("invalid period")
	}

	return &LeaderboardParams{
		Mode:     mode,
		Period:   table,
		Cursor:   cursorVal,
		Limit:    limit,
		Username: username,
	}, nil
}

// BuildLeaderboardQuery: generates SQL query string for the leaderboard
func buildLeaderboardQuery(joinType string) (string, error) {
	switch joinType {
	case "friends":
		// Join with "friends" table
		return `
			SELECT s.username, s.value, s.mode
			FROM scores s
			JOIN friends f ON f.friendname = s.username
			WHERE f.username = $1
			AND ($2::float8 IS NULL OR s.value < $2::float8)
			ORDER BY s.value DESC
			LIMIT $3;
			`, nil
	case "dailyscores", "monthlyscores", "yearlyscores":
		// Join with "period" table
		return fmt.Sprintf(`
			SELECT s.username, s.value, s.mode
			FROM scores s
			JOIN %s p ON s.id = p.score_id
			WHERE s.mode = $1
			AND ($2::float8 IS NULL OR s.value < $2::float8)
			ORDER BY s.value DESC
			LIMIT $3;
		`, joinType), nil
	default:
		return "", fmt.Errorf("invalid join type")
	}
}

// getLeaderboard retrieves leaderboard entries from the database for a given period and mode.
//
// Parameters:
//   - db: a pointer to the sql.DB database connection.
//   - tabletype: the name of t he table a join operation will be performed with to get the leaderboard contents.
//   - mode: the game mode to filter by (e.g., "singleplayer" or "multiplayer").
//   - limit: the maximum number of leaderboard entries to return.
//   - cursor: an optional sql.NullInt64 representing the score cursor for pagination.
//     If Valid is false, the cursor is ignored; otherwise, only scores less than the cursor are returned.
//   - username: the username of the player whose friends' leaderboard is to be retrieved (used when tabletype is "friends").
//
// Behavior:
//   - Builds a SQL query joining the scores table with the period-specific table.
//   - Filters entries by mode and optionally by cursor.
//   - Orders results by score descending.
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
	if (username != "") && (tabletype == "friends") {
		query, err = buildLeaderboardQuery("friends")
		if err != nil {
			return nil, fmt.Errorf("build query failed: %w", err)
		}
		rows, err = db.Query(query, username, cursor, limit)
		if err != nil {
			return nil, fmt.Errorf("query failed: %w", err)
		}

	} else if (tabletype == "dailyscores") || (tabletype == "monthlyscores") || (tabletype == "yearlyscores") {
		query, err = buildLeaderboardQuery(tabletype)
		if err != nil {
			return nil, fmt.Errorf("build query failed: %w", err)
		}
		rows, err = db.Query(query, mode, cursor, limit)
		if err != nil {
			return nil, fmt.Errorf("query failed: %w", err)
		}
	} else {
		return nil, fmt.Errorf("No valid query available")
	}

	defer rows.Close()

	var results []models.LeaderboardEntry
	for rows.Next() {
		var entry models.LeaderboardEntry
		if err := rows.Scan(&entry.Username, &entry.Score, &entry.Mode); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		results = append(results, entry)
	}
	return results, nil
}
