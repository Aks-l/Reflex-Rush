package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	util "backend-API/Utils"
)

// CreateScore inserts a new score for a user into the scores table.
// Expects: JSON body: {"user_id": int, "value": int}
// Returns: 201 Created on success, or appropriate error
func CreateScore(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:

			var body struct {
				UserID int `json:"user_id"`
				Value  int `json:"value"`
			}

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				util.LogError(err, "CreateScore: decode JSON body")
				util.WriteJSONError(w, "invalid JSON body", http.StatusBadRequest)
				return
			}

			if body.UserID == 0 {
				util.LogInfo("CreateScore: user_id is required, got 0")
				util.WriteJSONError(w, "user_id is required", http.StatusBadRequest)
				return
			}

			if _, err := db.ExecContext(r.Context(), "INSERT INTO scores(user_id, value) VALUES ($1, $2)", body.UserID, body.Value); err != nil {
				util.LogError(err, "CreateScore: insert score")
				util.WriteJSONError(w, "failed to insert score", http.StatusInternalServerError)
				return
			}

			util.WriteJSONResponse(w, map[string]string{"status": "score created"}, http.StatusCreated)

		default:
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
