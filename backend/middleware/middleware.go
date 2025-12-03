package middleware

import (
	"authmodule/pkg/authmodule"
	util "backend-API/Utils"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// Implements authmodule.AuthErrorHandler
type SimpleAuthErrorHandler struct{}

// HandleAuthError writes a JSON error response for authentication errors
// Params:
// - w: http.ResponseWriter to write the response to
// - r: the incoming HTTP request
// - err: the authentication error that occurred
func (h SimpleAuthErrorHandler) HandleAuthError(w http.ResponseWriter, r *http.Request, err error) {
	util.LogInfo("Authentication error: " + err.Error())
	util.WriteJSONError(w, "authentication required", http.StatusUnauthorized)
}

// adminMiddleware checks if the authenticated user is an admin
// Params:
// - next: the next http.Handler to call if the user is an admin
func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, isAdmin, ok := authmodule.GetUserFromContext(r)
		if !ok || !isAdmin {
			util.LogInfo("Admin middleware: access denied " + user)
			util.WriteJSONError(w, "admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// VerifyUsernameOwnership verifies that the authenticated user matches the username in the request body
//
// Params:
// - next: the next http.Handler to call if the username matches
//
// Returns 401 Unauthorized if:
// - The user is not authenticated (no username in context from AuthMiddleware)
//
// Returns 403 Forbidden if:
// - The authenticated username doesn't match the username in the request body
//
// Returns 400 Bad Request if:
// - The request body is not valid JSON
// - The username field is missing from the request body
//
// Example usage:
//
//	auth.AuthMiddlewareWithErrorHandler(errorHandler,
//	    middleware.VerifyUsernameOwnership(handlers.ScoreHandler(db)))
func VerifyUsernameOwnership(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get authenticated user from context
		authenticatedUser, _, ok := authmodule.GetUserFromContext(r)
		if !ok {
			util.LogInfo("VerifyUsernameOwnership: no authenticated user in context")
			util.WriteJSONError(w, "authentication required", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			util.LogError(err, "VerifyUsernameOwnership: failed to read body")
			util.WriteJSONError(w, "failed to read request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Parse JSON to extract username
		var requestData map[string]interface{}
		if err := json.Unmarshal(body, &requestData); err != nil {
			util.LogError(err, "VerifyUsernameOwnership: invalid JSON")
			util.WriteJSONError(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		// Extract username from request
		requestUsername, ok := requestData["username"].(string)
		if !ok || requestUsername == "" {
			util.LogInfo("VerifyUsernameOwnership: username field missing or invalid")
			util.WriteJSONError(w, "username field is required", http.StatusBadRequest)
			return
		}

		// Verify ownership
		if authenticatedUser != requestUsername {
			util.LogInfo("VerifyUsernameOwnership: user '" + authenticatedUser + "' attempted to post as '" + requestUsername + "'")
			util.WriteJSONError(w, "you can only submit data for your own account", http.StatusForbidden)
			return
		}

		// Recreate the request body for the next handler
		r.Body = io.NopCloser(bytes.NewReader(body))

		next.ServeHTTP(w, r)
	})
}
