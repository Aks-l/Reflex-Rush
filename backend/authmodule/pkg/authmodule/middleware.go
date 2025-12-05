package authmodule

import (
	"context"
	"net/http"
)

// contextKey is used for storing values in request context
type contextKey string

const (
	usernameKey  contextKey = "username"
	isAdminKey   contextKey = "isAdmin"
	authErrorKey contextKey = "authError"
)

// AuthErrorHandler handles authentication errors
// Users implement this interface to customize error responses
type AuthErrorHandler interface {
	HandleAuthError(w http.ResponseWriter, r *http.Request, err error)
}

// AuthMiddlewareWithErrorHandler validates tokens and uses the provided error handler
func (a *AuthModule) AuthMiddlewareWithErrorHandler(errorHandler AuthErrorHandler, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		session, err := a.ValidateSession(token)

		if err != nil {
			errorHandler.HandleAuthError(w, r, err)
			return
		}

		// Store user info in context
		ctx := context.WithValue(r.Context(), usernameKey, session.Username)
		ctx = context.WithValue(ctx, isAdminKey, session.IsAdmin)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AuthMiddleware validates session tokens and adds user info to context
// If auth fails, stores error in context - check with GetAuthError()
func (a *AuthModule) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		session, err := a.ValidateSession(token)

		var ctx context.Context
		if err != nil {
			// Store error in context
			ctx = context.WithValue(r.Context(), authErrorKey, err)
		} else {
			// Store user info in context
			ctx = context.WithValue(r.Context(), usernameKey, session.Username)
			ctx = context.WithValue(ctx, isAdminKey, session.IsAdmin)
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserFromContext retrieves authenticated user from context
// Returns username, isAdmin, and ok. If ok is false, auth failed -> check GetAuthError()
func GetUserFromContext(r *http.Request) (username string, isAdmin bool, ok bool) {
	username, ok1 := r.Context().Value(usernameKey).(string)
	isAdmin, ok2 := r.Context().Value(isAdminKey).(bool)
	return username, isAdmin, ok1 && ok2
}

// Returns a new context with the user info set
// Parameters:
//   - ctx: existing context
//   - username: username to set
//   - isAdmin: admin status to set
//
// Returns:
//   - context.Context: new context with user info
func SetUserInContext(ctx context.Context, username string, isAdmin bool) context.Context {
	ctx = context.WithValue(ctx, usernameKey, username)
	ctx = context.WithValue(ctx, isAdminKey, isAdmin)
	return ctx
}

// GetAuthError returns auth error from context
func GetAuthError(r *http.Request) (error, bool) {
	err, ok := r.Context().Value(authErrorKey).(error)
	return err, ok
}
