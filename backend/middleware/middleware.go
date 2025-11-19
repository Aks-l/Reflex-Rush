package middleware

import (
	"authmodule/pkg/authmodule"
	util "backend-API/Utils"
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
