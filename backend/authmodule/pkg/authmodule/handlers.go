package authmodule

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON writes a JSON response with the given status code
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("ERROR: Failed to encode JSON response:", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// writeError writes an error response in JSON format
func writeError(w http.ResponseWriter, statusCode int, err error) {
	writeJSON(w, statusCode, map[string]string{"error": err.Error()})
}

// DefaultErrorHandler is a simple error handler that returns JSON errors
type DefaultErrorHandler struct{}

// HandleAuthError implements AuthErrorHandler interface
// writes a 401 Unauthorized response with the error message
func (h *DefaultErrorHandler) HandleAuthError(w http.ResponseWriter, r *http.Request, err error) {
	writeError(w, http.StatusUnauthorized, err)
}

// LoginHandler wraps Login(), handles JSON and HTTP responses
// Possible errors:
//  - ErrInvalidBody: if the request body is malformed
//  - ErrInvalidCredentials: if the username or password is incorrect
// Example usage:
//  authModule.LoginHandler(w, r)
func (a *AuthModule) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		if Logger != nil {
			Logger.Printf("LoginHandler: method %s not allowed", r.Method)
		}
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed)
		return
	}

	resp, err := a.Login(r.Body)
	if err != nil {
		status := http.StatusInternalServerError
		if err == ErrInvalidCredentials {
			status = http.StatusUnauthorized
		} else if err == ErrInvalidBody {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// RefreshHandler wraps Refresh(), handles JSON and HTTP responses
//
// Possible errors:
//  - ErrInvalidBody: if the request body is malformed
//  - ErrInvalidRefresh: if the refresh token is invalid
// Example usage:
//  authModule.RefreshHandler(w, r)
func (a *AuthModule) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		if Logger != nil {
			Logger.Printf("RefreshHandler: method %s not allowed", r.Method)
		}
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed)
		return
	}

	resp, err := a.Refresh(r.Body)
	if err != nil {
		status := http.StatusUnauthorized
		if err == ErrInvalidBody {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// LogoutHandler wraps Logout(), handles JSON and HTTP responses
//
// Possible errors:
//  - ErrNoToken: if no session token is provided
//  - ErrInvalidBody: if the request body is malformed
// Example usage:
//  authModule.LogoutHandler(w, r)
func (a *AuthModule) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		if Logger != nil {
			Logger.Printf("LogoutHandler: method %s not allowed", r.Method)
		}
		writeError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed)
		return
	}

	sessionToken := r.Header.Get("Authorization")
	err := a.Logout(sessionToken, r.Body)
	if err != nil {
		status := http.StatusInternalServerError
		if err == ErrNoToken || err == ErrInvalidBody {
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully"})
}
