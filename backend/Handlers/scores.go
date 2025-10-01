package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	models "backend-API/Models"
	util "backend-API/Utils"
)

// TODO implement a system to make the handler work
func ScoreHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			createScore(db)(w, r)
		case http.MethodGet:
			idStr := r.PathValue("id")
			if idStr == "" {
				readAllScores(db)(w, r)
			} else {
				readScore(db, idStr)(w, r)
			}
		case http.MethodPut:
			updateScore(db)(w, r)
		case http.MethodDelete:
			deleteScore(db)(w, r)
		default:
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// CreateScore inserts a new score for a user into the scores table.
// Expects: JSON body: {"user_id": int, "value": int}
// Returns: 201 Created on success, or appropriate error
func createScore(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:

			var body struct {
				Username string `json:"username"`
				Mode     string `json:"mode"`
				Value    int    `json:"value"`
			}

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				util.LogError(err, "CreateScore: decode JSON body")
				util.WriteJSONError(w, "invalid JSON body", http.StatusBadRequest)
				return
			}

			tx, err := db.BeginTx(r.Context(), nil)
			if err != nil {
				util.WriteJSONError(w, "transaction Failedd", http.StatusInternalServerError)
				return
			}
			defer tx.Rollback()
			var scoreID int64
			err = tx.QueryRowContext(r.Context(),
				"INSERT INTO scores(username, mode, value) VALUES ($1, $2, $3) RETURNING id",
				body.Username, body.Mode, body.Value).Scan(&scoreID)
			if err != nil {
				util.LogError(err, "CreateScore: insert score")
				util.WriteJSONError(w, "failed to insert score", http.StatusInternalServerError)
				return
			}

			tables := []string{"dailyscores", "monthlyscores", "yearlyscores"}
			for _, table := range tables {
				if _, err := tx.ExecContext(r.Context(),
					fmt.Sprintf("INSERT INTO %s (score_id) VALUES ($1)", table),
					scoreID); err != nil {
					util.LogError(err, fmt.Sprintf("CreateScore: insert into %s", table))
					util.WriteJSONError(w, "failed to insert related score", http.StatusInternalServerError)
					return
				}
			}

			if err := tx.Commit(); err != nil {
				util.WriteJSONError(w, "Commit failed", http.StatusInternalServerError)
				return
			}

			util.WriteJSONResponse(w, map[string]string{"status": "score created"}, http.StatusCreated)

		default:
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func readAllScores(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(),
			`SELECT value, mode, username FROM scores`)
		if err != nil {
			util.LogError(err, "ReadAllScores: query failed")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var scores []models.LeaderboardEntry

		for rows.Next() {
			var row models.LeaderboardEntry
			if err := rows.Scan(&row.Score, &row.Mode, &row.Username); err != nil {
				util.LogError(err, "ReadAllScores: row scan failed")
				util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
				return
			}
			scores = append(scores, row)
		}

		// Check for errors from iterating over rows
		if err := rows.Err(); err != nil {
			util.LogError(err, "ReadAllScores: rows iteration error")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// Return all scores as JSON
		util.WriteJSONResponse(w, scores, http.StatusOK)
	}
}

// fetches a Score based on received id
// if not found returns an empty leaderboardEntry and the error
// otherwise returns an leaderboardEntry
func readScore(db *sql.DB, idStr string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Expecting ?id=123

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			util.WriteJSONError(w, "invalid id parameter", http.StatusBadRequest)
			return
		}

		var row models.LeaderboardEntry
		err = db.QueryRowContext(r.Context(),
			`SELECT value, mode, username FROM scores WHERE id = $1`, id).
			Scan(&row.Score, &row.Mode, &row.Username)

		if err != nil {
			if err == sql.ErrNoRows {
				util.WriteJSONError(w, "score not found", http.StatusNotFound)
				return
			}
			util.LogError(err, "ReadScore: query failed")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		util.WriteJSONResponse(w, row, http.StatusOK)
	}
}

// TODO allow partial updates
func updateScore(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Id       int    `json:"id"`
			Username string `json:"username"`
			Mode     string `json:"mode"`
			Value    int    `json:"value"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			util.LogError(err, "UpdateScore: decode JSON body")
			util.WriteJSONError(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		res, err := db.ExecContext(r.Context(),
			"UPDATE scores SET username = $1, mode = $2, value = $3 WHERE id = $4",
			body.Username, body.Mode, body.Value, body.Id)
		if err != nil {
			util.LogError(err, "UpdateScore: update score")
			util.WriteJSONError(w, "failed to update score", http.StatusInternalServerError)
			return
		}

		rowsAffected, err := res.RowsAffected()
		if err != nil {
			util.LogError(err, "UpdateScore: rows affected")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if rowsAffected == 0 {
			util.WriteJSONError(w, "score not found", http.StatusNotFound)
			return
		}

		util.WriteJSONResponse(w, map[string]string{"status": "Update Finished"}, http.StatusOK)
	}
}

func deleteScore(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Expecting ?id=123
		idStr := r.PathValue("id")
		if idStr == "" {
			util.WriteJSONError(w, "id query parameter required", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			util.LogError(err, "Invalid id: "+idStr)
			util.WriteJSONError(w, "invalid id parameter", http.StatusBadRequest)
			return
		}

		res, err := db.ExecContext(r.Context(), "DELETE FROM scores WHERE id = $1", id)
		if err != nil {
			util.LogError(err, "DeleteScore: query failed")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		rowsDeleted, err := res.RowsAffected()
		if err != nil {
			util.LogError(err, "DeleteScore: getting rows affected")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if rowsDeleted == 0 {
			util.LogError(err, "UpdateScore: decode JSON body")
			util.WriteJSONError(w, "score not found", http.StatusNotFound)
			return
		}

		util.WriteJSONResponse(w, map[string]string{"status": "score deleted"}, http.StatusOK)
	}
}
