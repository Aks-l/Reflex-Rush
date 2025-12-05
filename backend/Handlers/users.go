package handlers

import (
	globals "backend-API/Globals"
	models "backend-API/Models"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	util "backend-API/Utils"

	"github.com/go-playground/validator/v10"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

//TODO: move errors to separate package/file

// ErrAlreadyExists indicates an insert failed due to trying to create a record that already exists
var ErrAlreadyExists = errors.New("record already exists")

// ErrValidation indicates a request failed input validation
var ErrValidation = errors.New("validation error")

// RegisterUser validates input, hashes the password, and inserts the user and credentials in a single transaction
// Returns the created user model on success
// Possible errors:
//   - missing required fields (username, email, password)
//   - validation errors (invalid email format, username constraints, country code format, password strength)
//   - email or username already exists
//   - database errors during insertion
func RegisterUser(ctx context.Context, db DBExecutor, u models.NewUserStruct) (models.User, error) {
	if u.Username == "" || u.Email == "" || u.Password == "" {
		return models.User{}, fmt.Errorf("%w: missing required fields: username, email, and password", ErrValidation)
	}

	if len(u.Password) < 8 {
		return models.User{}, fmt.Errorf("%w: password must be at least 8 characters", ErrValidation)
	}

	// Validate fields based on struct tags
	validate := validator.New()
	if err := validate.Struct(u); err != nil {
		return models.User{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	// Check for existing email or username
	var exists bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", u.Email).Scan(&exists); err != nil {
		return models.User{}, fmt.Errorf("email check failed: %w", err)
	}
	if exists {
		return models.User{}, ErrAlreadyExists
	}
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", u.Username).Scan(&exists); err != nil {
		return models.User{}, fmt.Errorf("username check failed: %w", err)
	}
	if exists {
		return models.User{}, ErrAlreadyExists
	}

	// TODO: evaluate cost and password strength
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback()

	var id int64
	var createdAt time.Time
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO users (email, username, display_name, country_code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`, u.Email, u.Username, u.DisplayName, u.CountryCode).Scan(&id, &createdAt); err != nil {

		// Check for unique violation
		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "23505" {
			return models.User{}, ErrAlreadyExists
		}

		return models.User{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO login_details (username, password_hash)
		VALUES ($1, $2)
	`, u.Username, string(hash)); err != nil {
		return models.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.User{}, err
	}

	email := u.Email
	uname := u.Username
	return models.User{
		ID:          id,
		Email:       &email,
		Username:    &uname,
		DisplayName: u.DisplayName,
		CountryCode: u.CountryCode,
		CreatedAt:   createdAt,
	}, nil
}

// getUserByID fetches a user by id and returns the public model
// Returns sql.ErrNoRows if not found
// Possible errors:
//   - sql.ErrNoRows if user with given ID does not exist
//   - database errors during query
func getUserByID(ctx context.Context, db DBExecutor, id int64) (models.User, error) {
	var row models.UserRow
	if err := db.QueryRowContext(ctx, `
		SELECT id, email, username, display_name, country_code, created_at
		FROM users WHERE id = $1
	`, id).Scan(&row.ID, &row.Email, &row.Username, &row.DisplayName, &row.CountryCode, &row.CreatedAt); err != nil {

		return models.User{}, err
	}

	return row.ToModel(), nil
}

// @Summary Get total user count
// @Description Returns the total number of registered users in the system
// @Tags users
// @Produce json
// @Success 200 {object} map[string]int "count: total number of users"
// @Failure 405 {object} utilities.ErrorResponse "Method not allowed"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users/count [get]
func CountUsers(db *sql.DB) http.HandlerFunc {
	// Wrap the *sql.DB in an adapter to satisfy the DBExecutor interface
	dbExec := &SQLDBAdapter{DB: db}
	return CountUsersWithExecutor(dbExec)
}

// CountUsersWithExecutor is the testable version that accepts a DBExecutor interface
func CountUsersWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			util.LogInfo(fmt.Sprintf("CountUsers: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var n int
		if err := db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM users").Scan(&n); err != nil {
			util.LogError(err, "CountUsers: query row")
			util.WriteJSONError(w, "failed to get user count", http.StatusInternalServerError)
			return
		}

		util.WriteJSONResponse(w, map[string]int{"count": n}, http.StatusOK)
	}
}

// UpdateUser updates user fields based on the provided map of updates
// Only fields present in the updates map are modified
// Returns the updated user model or an error
// Possible errors:
//   - no fields to update
//   - validation errors for provided fields
//   - user with given ID does not exist
//   - database errors during update
func UpdateUser(ctx context.Context, db DBExecutor, id int64, updates map[string]interface{}) (models.User, error) {

	if len(updates) == 0 {
		return models.User{}, fmt.Errorf("no fields to update")
	}

	// Validate fields using struct tags
	validate := validator.New()
	temp := models.UserDataStruct{}

	updateBytes, err := json.Marshal(updates)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to marshal updates: %v", err)
	}

	err = json.Unmarshal(updateBytes, &temp)
	if err != nil {
		return models.User{}, fmt.Errorf("invalid update data: %v", err)
	}

	if err := validate.Struct(temp); err != nil {
		return models.User{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	user, err := getUserByID(ctx, db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, sql.ErrNoRows
		}
		return models.User{}, fmt.Errorf("failed to get user by ID: %w", err)
	}

	// Apply updates to user
	if temp.Email != nil {
		user.Email = temp.Email
	}

	if temp.Username != nil {
		user.Username = temp.Username
	}

	if temp.DisplayName != nil {
		user.DisplayName = temp.DisplayName //TODO: maybe deny multiple users with same display name
	}

	if temp.CountryCode != nil {
		user.CountryCode = temp.CountryCode
	}

	// Convert pointer fields to driver-compatible values (string or NULL)
	var emailVal interface{}
	if user.Email != nil {
		emailVal = *user.Email
	} else {
		emailVal = nil
	}
	var usernameVal interface{}
	if user.Username != nil {
		usernameVal = *user.Username
	} else {
		usernameVal = nil
	}
	var displayNameVal interface{}
	if user.DisplayName != nil {
		displayNameVal = *user.DisplayName
	} else {
		displayNameVal = nil
	}
	var countryCodeVal interface{}
	if user.CountryCode != nil {
		countryCodeVal = *user.CountryCode
	} else {
		countryCodeVal = nil
	}

	_, err = db.ExecContext(ctx, `
		UPDATE users
		SET email = $1, username = $2, display_name = $3, country_code = $4
		WHERE id = $5
	`, emailVal, usernameVal, displayNameVal, countryCodeVal, id)

	if err != nil {
		return models.User{}, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser removes a user from the database
// Returns nil on success or an error
// Possible errors:
//   - database errors during deletion
func DeleteUser(ctx context.Context, db DBExecutor, id int64) error {
	res, err := db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// validateID checks if the provided ID string is a valid integer ID
// Returns the parsed int64 ID or an error if invalid
// Possible errors:
//   - missing ID
//   - non-integer ID
//   - negative or zero ID
func validateID(id string) (int64, error) {
	if id == "" {
		return 0, fmt.Errorf("missing ID: no ID provided")
	}

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid ID: %v", err)
	}

	if idInt <= 0 {
		return 0, fmt.Errorf("invalid ID: must be a positive integer, got %d", idInt)
	}

	return idInt, nil
}

// Gets a single user by ID
// Expects: GET request with "id" query parameter and valid authentication
// Returns: 200 OK with user details, or appropriate error
//
// @Summary Get user by ID
// @Description Retrieves user information by user ID. Requires authentication.
// @Tags users
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id query int true "User ID"
// @Success 200 {object} models.User "User data"
// @Failure 400 {object} utilities.ErrorResponse "Invalid or missing user ID"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 404 {object} utilities.ErrorResponse "User not found"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users [get]
func getUserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return getUserHandlerWithExecutor(dbExec)
}

func getUserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get userdata by ID
		id := r.URL.Query().Get("id")
		if id == "" {
			util.LogInfo("UserHandler: missing user ID in query")
			util.WriteJSONError(w, "missing user ID", http.StatusBadRequest)
			return
		}

		userID, err := validateID(id)
		if err != nil {
			util.LogError(err, "UserHandler: validateID")
			util.WriteJSONError(w, fmt.Sprintf("invalid user ID: %v", err), http.StatusBadRequest)
			return
		}

		user, err := getUserByID(r.Context(), db, userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				util.LogError(err, fmt.Sprintf("UserHandler: user not found: %d", userID))
				util.WriteJSONError(w, "user not found", http.StatusNotFound)
				return
			}
			util.LogError(err, "UserHandler: GetUserByID")
			util.WriteJSONError(w, "failed to get user", http.StatusInternalServerError)
			return
		}

		util.WriteJSONResponse(w, user, http.StatusOK)
	}
}

// Creates a new user account with the provided information
// Expects: POST request with user data in JSON format
// Returns: 201 Created with user details, or appropriate error
//
// @Summary Register a new user
// @Description Creates a new user account with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.NewUserStruct true "User registration data"
// @Success 201 {object} models.User "Created user data"
// @Failure 400 {object} utilities.ErrorResponse "Invalid request body or validation error"
// @Failure 409 {object} utilities.ErrorResponse "Email or username already exists"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users [post]
func postUserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return postUserHandlerWithExecutor(dbExec)
}

func postUserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Register a new user
		var user models.NewUserStruct
		var requestBody, err = io.ReadAll(r.Body)
		defer util.SafeClose(r.Body, "UserHandler: close request body")

		if err != nil {
			util.LogError(err, "UserHandler: read request body")
			util.WriteJSONError(w, fmt.Sprintf("failed to read request body: %v", err), http.StatusBadRequest)
			return
		}

		if err := json.Unmarshal(requestBody, &user); err != nil {
			util.LogError(err, "UserHandler: parse json")
			util.WriteJSONError(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
			return
		}

		created, err := RegisterUser(r.Context(), db, user)
		if err != nil {
			if errors.Is(err, ErrValidation) {
				util.LogError(err, "UserHandler: validation error")
				util.WriteJSONError(w, err.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, ErrAlreadyExists) {
				util.LogError(err, "UserHandler: user already exists")
				util.WriteJSONError(w, "email or username already exists", http.StatusConflict)
				return
			}

			util.LogError(err, "UserHandler: CreateUserWithPassword")
			util.WriteJSONError(w, fmt.Sprintf("failed to create user: %v", user.Username), http.StatusInternalServerError)
			return
		}

		util.WriteJSONResponse(w, created, http.StatusCreated)
	}
}

// Deletes a user by ID
// Expects: DELETE request with "id" query parameter and admin authentication
// Returns: 200 OK on success, or appropriate error
//
// @Summary Delete a user
// @Description Removes a user from the system by user ID. Requires admin authentication.
// @Tags users
// @Produce json
// @Param Authorization header string true "Bearer <token> - admin required"
// @Param id query int true "User ID"
// @Success 200 {object} map[string]string "User deleted successfully"
// @Failure 400 {object} utilities.ErrorResponse "Invalid or missing user ID"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 403 {object} utilities.ErrorResponse "Admin access required"
// @Failure 404 {object} utilities.ErrorResponse "User not found"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users [delete]
func deleteUserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return deleteUserHandlerWithExecutor(dbExec)
}

func deleteUserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Delete user
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			util.LogInfo("UserHandler: missing user ID in query for delete")
			util.WriteJSONError(w, "missing user ID", http.StatusBadRequest)
			return
		}

		id, err := validateID(idStr)
		if err != nil {
			util.LogError(err, "UserHandler: validateID")
			util.WriteJSONError(w, fmt.Sprintf("invalid user ID: %v", idStr), http.StatusBadRequest)
			return
		}

		if err := DeleteUser(r.Context(), db, id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				util.LogError(err, fmt.Sprintf("UserHandler: user not found: %d", id))
				util.WriteJSONError(w, "user not found", http.StatusNotFound)
				return
			}

			util.LogError(err, "UserHandler: DeleteUser")
			util.WriteJSONError(w, fmt.Sprintf("failed to delete user: %v", idStr), http.StatusInternalServerError) //TODO: maybe not expose internal error
			return
		}

		util.WriteJSONResponse(w, map[string]string{"status": "user deleted"}, http.StatusOK)
	}
}

// Updates user fields based on provided data
// Expects: PUT request with "id" query parameter and update data in JSON body
// Requires admin authentication
// Returns: 200 OK with updated user details, or appropriate error
//
// @Summary Update user information
// @Description Updates user fields based on provided data. Requires admin authentication.
// @Tags users
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token> - admin required"
// @Param id query int true "User ID"
// @Param updates body models.UserDataStruct true "Fields to update"
// @Success 200 {object} models.User "Updated user data"
// @Failure 400 {object} utilities.ErrorResponse "Invalid request body, missing ID, or validation error"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 403 {object} utilities.ErrorResponse "Admin access required"
// @Failure 404 {object} utilities.ErrorResponse "User not found"
// @Failure 409 {object} utilities.ErrorResponse "Email or username already exists"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users [put]
func putUserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return putUserHandlerWithExecutor(dbExec)
}

func putUserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Update user
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			util.LogInfo("UserHandler: missing user ID in query for update")
			util.WriteJSONError(w, "missing user ID", http.StatusBadRequest)
			return
		}

		id, err := validateID(idStr)
		if err != nil {
			util.LogError(err, "UserHandler: validateID")
			util.WriteJSONError(w, fmt.Sprintf("invalid user ID: %v", idStr), http.StatusBadRequest)
			return
		}

		var updates map[string]interface{}
		body, err := io.ReadAll(r.Body)
		defer util.SafeClose(r.Body, "UserHandler: close request body (update)")
		if err != nil {
			util.LogError(err, "UserHandler: read request body (update)")
			util.WriteJSONError(w, "failed to read request body", http.StatusBadRequest)
			return
		}

		if err := json.Unmarshal(body, &updates); err != nil {
			util.LogError(err, "UserHandler: parse json (update)")
			util.WriteJSONError(w, "invalid request body", http.StatusBadRequest)
			return
		}

		user, err := UpdateUser(r.Context(), db, id, updates)
		if err != nil {
			util.LogError(err, "UserHandler: UpdateUser")
			if errors.Is(err, sql.ErrNoRows) {
				util.WriteJSONError(w, "user not found", http.StatusNotFound)
				return
			}
			if errors.Is(err, ErrValidation) {
				util.WriteJSONError(w, "invalid request body", http.StatusBadRequest)
				return
			}
			// Check for unique violation
			var pgErr *pq.Error

			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				util.WriteJSONError(w, "email or username already exists", http.StatusConflict)
				return
			}

			util.WriteJSONError(w, "failed to update user", http.StatusInternalServerError)
			return
		}

		util.WriteJSONResponse(w, user, http.StatusOK)
	}
}

// Updates user fields based on provided data
// Expects: PATCH request with "id" query parameter and update data in JSON body
// Requires admin authentication
// Returns: 200 OK with updated user details, or appropriate error
//
// @Summary Update user information (partial)
// @Description Updates user fields based on provided data (partial update supported). Requires admin authentication.
// @Tags users
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token> - admin required"
// @Param id query int true "User ID"
// @Param updates body models.UserDataStruct true "Fields to update"
// @Success 200 {object} models.User "Updated user data"
// @Failure 400 {object} utilities.ErrorResponse "Invalid request body, missing ID, or validation error"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 403 {object} utilities.ErrorResponse "Admin access required"
// @Failure 404 {object} utilities.ErrorResponse "User not found"
// @Failure 409 {object} utilities.ErrorResponse "Email or username already exists"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users [patch]
func patchUserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return patchUserHandlerWithExecutor(dbExec)
}

func patchUserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Update user (same as PUT)
		putUserHandlerWithExecutor(db)(w, r)
	}
}

// UserHandler routes HTTP requests for user-related operations based on the request method.
// All responses are returned as JSON with appropriate status codes.
// This is an internal router - see individual endpoint documentation for:
// GET /users?id=, POST /users, PUT /users?id=, PATCH /users?id=, DELETE /users?id=
func UserHandler(db *sql.DB) http.HandlerFunc {
	dbExec := &SQLDBAdapter{DB: db}
	return UserHandlerWithExecutor(dbExec)
}

func UserHandlerWithExecutor(db DBExecutor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		util.LogInfo(fmt.Sprintf("Request received by UserHandler: %s %s", r.Method, r.URL.Path))
		switch r.Method {
		case http.MethodGet:
			getUserHandlerWithExecutor(db)(w, r)
		case http.MethodPost:
			postUserHandlerWithExecutor(db)(w, r)
		case http.MethodDelete:
			deleteUserHandlerWithExecutor(db)(w, r)
		case http.MethodPut:
			putUserHandlerWithExecutor(db)(w, r)
		case http.MethodPatch:
			patchUserHandlerWithExecutor(db)(w, r)
		default:
			util.LogInfo(fmt.Sprintf("UserHandler: method not allowed: %s", r.Method))
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// RankedLimitsResponse is the response for the ranked limits endpoint
type RankedLimitsResponse struct {
	RankedGamesLeft int   `json:"ranked_games_left"`
	ResetInSeconds  int64 `json:"reset_in_seconds"`
}

// checkAndResetRankedGames checks if 24 hours have passed since last reset and resets if needed
// Returns the current ranked_games_left after potential reset
//
// Params:
//   - db: database connection
//   - username: the username to check and reset ranked games for
//
// Returns:
//   - rankedGamesLeft: the current number of ranked games left
//   - lastReset: the time of the last reset
//   - error: any error encountered
//
// Possible errors:
//   - Failed to query user ranked data
//   - Failed to update ranked games
func checkAndResetRankedGames(ctx context.Context, db *sql.DB, username string) (int, time.Time, error) {
	var rankedGamesLeft int
	var lastReset time.Time

	err := db.QueryRowContext(ctx, `
		SELECT ranked_games_left, last_ranked_reset FROM users WHERE username = $1
	`, username).Scan(&rankedGamesLeft, &lastReset)
	if err != nil {
		return 0, time.Time{}, err
	}

	if time.Since(lastReset).Hours() >= globals.LimitResetHours {
		_, err = db.ExecContext(ctx, `
			UPDATE users SET ranked_games_left = $1, last_ranked_reset = now() WHERE username = $2
		`, globals.MaxRankedGamesPerDay, username)
		if err != nil {
			return 0, time.Time{}, err
		}
		return globals.MaxRankedGamesPerDay, time.Now(), nil
	}

	return rankedGamesLeft, lastReset, nil
}

// DecrementRankedGames decreases the ranked games counter for a user
//
// Params:
//   - db: database connection
//   - username: the username to decrement ranked games for
//
// Returns:
//   - newCount: the new number of ranked games left after decrement
//   - error: any error encountered
//
// Possible errors:
//   - No ranked games remaining to decrement
//   - Failed to decrement ranked games
func DecrementRankedGames(ctx context.Context, db *sql.DB, username string) (int, error) {
	current, _, err := checkAndResetRankedGames(ctx, db, username)
	if err != nil {
		return 0, err
	}

	if current <= 0 {
		return 0, fmt.Errorf("no ranked games remaining")
	}

	var newCount int
	err = db.QueryRowContext(ctx, `
		UPDATE users SET ranked_games_left = ranked_games_left - 1 
		WHERE username = $1 AND ranked_games_left > 0
		RETURNING ranked_games_left
	`, username).Scan(&newCount)
	if err != nil {
		return 0, err
	}

	return newCount, nil
}

// CanPlayRanked checks if a user has ranked games remaining
func CanPlayRanked(ctx context.Context, db *sql.DB, username string) (bool, error) {
	remaining, _, err := checkAndResetRankedGames(ctx, db, username)
	if err != nil {
		return false, err
	}
	return remaining > 0, nil
}

// GetRankedLimits returns the current ranked limits for the specified user.
// Requires authentication.
//
// @Summary Get ranked game limits
// @Description Returns the number of ranked games remaining for a user. Requires authentication.
// @Tags users
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param username path string true "Username"
// @Success 200 {object} RankedLimitsResponse "Ranked limits data"
// @Failure 400 {object} utilities.ErrorResponse "Missing username"
// @Failure 401 {object} utilities.ErrorResponse "Authentication required"
// @Failure 404 {object} utilities.ErrorResponse "User not found"
// @Failure 405 {object} utilities.ErrorResponse "Method not allowed"
// @Failure 500 {object} utilities.ErrorResponse "Internal server error"
// @Router /users/{username}/ranked-limits [get]
func GetRankedLimits(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			util.WriteJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.PathValue("username")
		if username == "" {
			util.WriteJSONError(w, "username is required", http.StatusBadRequest)
			return
		}

		rankedLeft, lastReset, err := checkAndResetRankedGames(r.Context(), db, username)
		if err != nil {
			if err == sql.ErrNoRows {
				util.WriteJSONError(w, "user not found", http.StatusNotFound)
				return
			}
			util.LogError(err, "GetRankedLimits: checkAndResetRankedGames")
			util.WriteJSONError(w, "failed to get ranked limits", http.StatusInternalServerError)
			return
		}

		resetTime := lastReset.Add(globals.LimitResetHours * time.Hour)
		resetInSeconds := int64(time.Until(resetTime).Seconds())
		if resetInSeconds < 0 {
			resetInSeconds = 0
		}

		util.WriteJSONResponse(w, RankedLimitsResponse{
			RankedGamesLeft: rankedLeft,
			ResetInSeconds:  resetInSeconds,
		}, http.StatusOK)
	}
}
