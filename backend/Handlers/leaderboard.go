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
	Cursor string
	Limit  int
}

// LeaderboardHandler: returns an HTTP handler function that serves the leaderboard endpoint.
// It handles GET requests, parses query parameters using ParseLeaderboardParams,
// queries the database for leaderboard entries using GetLeaderboard,
// and writes a JSON response with the results or an appropriate error.
func LeaderboardHandler(db *sql.DB) http.HandlerFunc {
	log.Println("Leaderboard handler initialized")
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			util.LogInfo(fmt.Sprintf("Leaderboard: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse query parameters
		params, err := ParseLeaderboardParams(r)
		if err != nil {
			util.WriteJSONError(w, err.Error(), http.StatusBadRequest)
			log.Println("param parse error:", err)
			return
		}

		// Query database
		results, err := GetLeaderboard(db, params.Period, params.Mode, params.Limit)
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
func ParseLeaderboardParams(r *http.Request) (*LeaderboardParams, error) {
	mode := r.URL.Query().Get("mode")
	period := r.URL.Query().Get("period")
	cursor := r.URL.Query().Get("cursor")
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

	if cursor == "" {
		return nil, fmt.Errorf("cursor is required")
	}

	return &LeaderboardParams{
		Mode:   mode,
		Period: table,
		Cursor: cursor,
		Limit:  limit,
	}, nil
}

// BuildLeaderboardQuery: generates SQL query string for the leaderboard
func BuildLeaderboardQuery(periodTable string) string {
	return fmt.Sprintf(`
		SELECT u.username, s.value, s.mode
		FROM scores s
		JOIN %s p ON s.id = p.score_id
		JOIN users u ON u.id = s.user_id
		WHERE s.mode = $1
		ORDER BY s.value DESC
		LIMIT $2`, periodTable)
}

// GetLeaderboard retrieves leaderboard entries from the database
func GetLeaderboard(db *sql.DB, periodTable, mode string, limit int) ([]models.LeaderboardEntry, error) {
	query := BuildLeaderboardQuery(periodTable)
	rows, err := db.Query(query, mode, limit)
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
