package handlers

import (
	models "backend-API/Models"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	util "backend-API/Utils"
)

/**
*
*
*
 */
func leaderboardHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// reads url parameters
		mode := r.PathValue("mode")
		if mode == "" {
			util.WriteJSONError(w, "mode is required", http.StatusBadRequest)
			log.Println("mode required")
			return
		}
		period := r.PathValue("period")
		if period == "" {
			util.WriteJSONError(w, "period is required", http.StatusBadRequest)
			log.Println("period required")
			return
		}
		cursor := r.PathValue("cursor")
		if cursor == "" {
			util.WriteJSONError(w, "cursor is required", http.StatusBadRequest)
			log.Println("cursor required")
			return
		}
		limitStr := r.URL.Query().Get("limit")
		limit := 20 // default
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}
		// Input validation
		validModes := map[string]bool{"singleplayer": true, "multiplayer": true}
		validPeriods := map[string]bool{"dailyScore": true, "monthlyScore": true, "yearlyScore": true}

		if !validModes[mode] {
			util.WriteJSONError(w, "invalid mode", http.StatusBadRequest)
			log.Println("invalid mode")
			return
		}

		if !validPeriods[period] {
			util.WriteJSONError(w, "invalid period", http.StatusBadRequest)
			log.Println("invalid period")
			return
		}

		query := fmt.Sprintf(`
		SELECT username, value, mode
		FROM Scores 
		JOIN %s ON Scores.id = Score_id
		WHERE mode = $1
		ORDER BY value DESC
		LIMIT $2`, period)

		rows, err := db.Query(query, mode, limit)
		if err != nil {
			util.WriteJSONError(w, "db query failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var results []models.LeaderboardEntry
		for rows.Next() {
			var entry models.LeaderboardEntry
			if err := rows.Scan(&entry.Username, &entry.Score, &entry.Mode); err != nil {
				util.WriteJSONError(w, "db scan failed", http.StatusInternalServerError)
				return
			}
			results = append(results, entry)
		}

	default:
		util.LogInfo(fmt.Sprintf("CountUsers: method not allowed: %s", r.Method))
		util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

}
