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

// ScoreHandler routes HTTP requests for score-related operations based on the request method.
//   - POST:   calls createScore to add a new score.
//   - GET:    if "id" is provided in the path, calls readScore to fetch a single score;
//     if no "id" is provided, calls readAllScores to fetch all scores.
//   - PUT:    calls updateScore to update an existing score.
//   - DELETE: calls deleteScore to remove a score by ID.
//   - Any other HTTP method responds with "method not allowed".
//
// All responses are returned as JSON with appropriate status codes.
// This is an internal router - see individual endpoint documentation for:
// POST /scores/, GET /scores/, GET /scores/{id}/, PUT /scores/, DELETE /scores/{id}/
func ScoreHandler(db *sql.DB) http.HandlerFunc {
	// Wrap the *sql.DB in an adapter to satisfy the DBExecutor interface
	dbExec := &SQLDBAdapter{DB: db}
	return ScoreHandlerWithExecutor(dbExec)
}

// ScoreHandlerWithExecutor is the testable version that accepts a DBExecutor interface.
// This allows dependency injection of mock databases for testing.
func ScoreHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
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
// Expects: JSON body: {"username": string, "mode": string, "value": float}
// Returns: 201 Created on success, or appropriate error
//
// @Summary Create a new score
// @Description Adds a new score for a user and creates entries in daily, monthly, and yearly score tables. Requires authentication - user can only submit their own scores.
// @Tags scores
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param score body object{username=string,mode=string,value=number} true "Score data"
// @Success 201 {object} map[string]string "Score created successfully with ID"
// @Failure 400 {object} utilities.ErrorResponse "Invalid JSON body or missing required fields"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 500 {object} utilities.ErrorResponse "Failed to insert score"
// @Router /scores/ [post]
func createScore(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:

			var body struct {
				Username string  `json:"username"`
				Mode     string  `json:"mode"`
				Value    float32 `json:"value"`
			}

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				util.LogError(err, "CreateScore: decode JSON body")
				util.WriteJSONError(w, "invalid JSON body", http.StatusBadRequest)
				return
			}

			// Check required fields
			if body.Username == "" || body.Mode == "" {
				util.WriteJSONError(w, "username and mode are required", http.StatusBadRequest)
				return
			}

			// Check if value is negative
			if body.Value < 0 {
				util.WriteJSONError(w, "value must be non-negative", http.StatusBadRequest)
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

			util.WriteJSONResponse(w, map[string]string{"status": "score created", "id": fmt.Sprintf("%d", scoreID)}, http.StatusCreated)

		default:
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// Fetches all scores from the database, returning them as JSON
// Expects: GET request with valid authentication
// Returns: 200 OK with list of scores, or appropriate error
//
// @Summary Get all scores
// @Description Retrieves all scores from the database. Requires authentication.
// @Tags scores
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Success 200 {array} models.LeaderboardEntry "List of all scores"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /scores/ [get]
func readAllScores(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(),
			`SELECT s.value, s.mode, COALESCE(u.display_name, s.username) as display_name 
			FROM scores s
			JOIN users u ON u.username = s.username`)
		if err != nil {
			util.LogError(err, "ReadAllScores: query failed")
			util.WriteJSONError(w, "internal server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var scores []models.LeaderboardEntry

		for rows.Next() {
			var row models.LeaderboardEntry
			if err := rows.Scan(&row.Score, &row.Mode, &row.Displayname); err != nil {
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

// fetches a single Score based on received id
// if not found returns an empty leaderboardEntry and the error
// otherwise returns score as JSON
// Expects: GET request with "id" path parameter and valid authentication
// Returns: 200 OK with score details, or appropriate error
//
// @Summary Get score by ID
// @Description Retrieves a single score by its ID. Requires authentication.
// @Tags scores
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Score ID"
// @Success 200 {object} models.LeaderboardEntry "Score details"
// @Failure 400 {object} utilities.ErrorResponse "Invalid ID parameter"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 404 {object} utilities.ErrorResponse "Score not found"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /scores/{id}/ [get]
func readScore(db DBExecutor, idStr string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Expecting ?id=123

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			util.WriteJSONError(w, "invalid id parameter", http.StatusBadRequest)
			return
		}

		var row models.LeaderboardEntry
		err = db.QueryRowContext(r.Context(),
			`SELECT s.value, s.mode, COALESCE(u.display_name, s.username) as display_name 
			FROM scores s
			JOIN users u ON u.username = s.username
			WHERE s.id = $1`, id).
			Scan(&row.Score, &row.Mode, &row.Displayname)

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

// updateScore handles HTTP requests to update a score in the database.
// It expects a JSON body containing the score's ID, username, mode, and value.
// If the score with the given ID is not found, it responds with a 404 error.
// If the update succeeds, it responds with a success message.
// Any JSON decoding errors or database errors are returned with appropriate HTTP status codes.
// Requires admin authentication.
//
// @Summary Update a score
// @Description Updates an existing score by ID. Requires admin authentication.
// @Tags scores
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token> - admin required"
// @Param score body object{id=int,username=string,mode=string,value=number} true "Score update data"
// @Success 200 {object} map[string]string "Score updated successfully"
// @Failure 400 {object} utilities.ErrorResponse "Invalid JSON body"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 403 {object} utilities.ErrorResponse "Admin access required"
// @Failure 404 {object} utilities.ErrorResponse "Score not found"
// @Failure 500 {object} utilities.ErrorResponse "Failed to update score"
// @Router /scores/ [put]
func updateScore(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Id       int     `json:"id"`
			Username string  `json:"username"`
			Mode     string  `json:"mode"`
			Value    float64 `json:"value"`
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

// deleteScore handles HTTP requests to delete a score from the database.
// It expects an "id" path parameter specifying the score to delete.
// If the score with the given ID is not found, it responds with a 404 error.
// On successful deletion, it responds with a success message.
// Any errors in parsing the ID or executing the database query are returned with appropriate HTTP status codes.
// Requires admin authentication.
//
// @Summary Delete a score
// @Description Deletes a score by ID. Requires admin authentication.
// @Tags scores
// @Produce json
// @Param Authorization header string true "Bearer <token> - admin required"
// @Param id path int true "Score ID"
// @Success 200 {object} map[string]string "Score deleted successfully"
// @Failure 400 {object} utilities.ErrorResponse "Invalid or missing ID parameter"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 403 {object} utilities.ErrorResponse "Admin access required"
// @Failure 404 {object} utilities.ErrorResponse "Score not found"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /scores/{id}/ [delete]
func deleteScore(db DBExecutor) http.HandlerFunc {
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
