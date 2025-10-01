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
	Mode   string
	Period string
	Cursor sql.NullInt64
	Limit  int
}

// LeaderboardHandler: returns an HTTP handler function that serves the leaderboard endpoint.
// It handles GET requests, parses query parameters using ParseLeaderboardParams,
// queries the database for leaderboard entries using GetLeaderboard,
// and writes a JSON response with the results or an appropriate error.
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
		results, err := getLeaderboard(db, params.Period, params.Mode, params.Limit, params.Cursor)
		if err != nil {
			util.WriteJSONError(w, "db query failed", http.StatusInternalServerError)
			log.Println("db error:", err)
			return
		}

		util.WriteJSONResponse(w, results, http.StatusOK)
	}
}

// ParseLeaderboardParams: parses and validates the query parameters for the leaderboard endpoint.
// It reads "mode", "period", "cursor", and optional "limit" from the request URL query.
// Returns a LeaderboardParams struct if valid, or an error if any required parameter is missing or invalid.
func parseLeaderboardParams(r *http.Request) (*LeaderboardParams, error) {
	mode := r.URL.Query().Get("mode")
	period := r.URL.Query().Get("period")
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

	limit := 20 // incase limit is not set

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	validModes := map[string]bool{"singleplayer": true, "multiplayer": true}
	validPeriods := map[string]string{
		"dailyscores":   "dailyscores",
		"monthlyscores": "monthlyscores",
		"yearlyscores":  "yearlyscores",
	}

	if !validModes[mode] {
		return nil, fmt.Errorf("invalid mode")
	}

	table, ok := validPeriods[period]
	if !ok {
		return nil, fmt.Errorf("invalid period")
	}

	return &LeaderboardParams{
		Mode:   mode,
		Period: table,
		Cursor: cursorVal,
		Limit:  limit,
	}, nil
}

// BuildLeaderboardQuery: generates SQL query string for the leaderboard
func buildLeaderboardQuery(periodTable string) string {
	return fmt.Sprintf(`
		SELECT s.username, s.value, s.mode
		FROM scores s
		JOIN %s p ON s.id = p.score_id
		WHERE s.mode = $1
		AND ($2::integer IS NULL OR s.value < $2::integer)
		ORDER BY s.value DESC
		LIMIT $3;
	`, periodTable)
}

// GetLeaderboard retrieves leaderboard entries from the database
func getLeaderboard(db *sql.DB, periodTable, mode string, limit int, cursor sql.NullInt64) ([]models.LeaderboardEntry, error) {
	query := buildLeaderboardQuery(periodTable)
	rows, err := db.Query(query, mode, cursor, limit)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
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
