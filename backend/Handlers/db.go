package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	util "backend-API/Utils"
)

// DBPing checks database connection with a ping
// Expects: GET /db/ping
// Returns: 200 OK with {"status": "db ok"} if reachable, or 503 if not
// Possible errors:
//   - method not allowed for non-GET requests
//   - database not reachable within 2 seconds
//
// @Summary Check database health
// @Description Pings the database to verify connectivity (2-second timeout)
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string "Database is reachable"
// @Failure 405 {object} utilities.ErrorResponse "Method not allowed"
// @Failure 503 {object} utilities.ErrorResponse "Database not reachable"
// @Router /db/health [get]
func DBPing(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			util.LogInfo(fmt.Sprintf("DBPing: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 2-second timeout for the ping
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			util.WriteJSONError(w, "database not reachable", http.StatusServiceUnavailable)
			util.LogInfo("DBPing: database not reachable")
			return
		}

		util.WriteJSONResponse(w, map[string]string{"status": "db ok"}, http.StatusOK)
	}
}
