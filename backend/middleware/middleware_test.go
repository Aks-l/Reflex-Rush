package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"authmodule/pkg/authmodule"
)

// ========================================
// TEST: AdminMiddleware
// ========================================
// Tests that AdminMiddleware correctly blocks non-admin users and allows admin users.

func TestAdminMiddleware_BlocksNonAdmin(t *testing.T) {
	// Create a simple handler that should only be reached by admins
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("admin access granted"))
	})

	handler := AdminMiddleware(nextHandler)

	tests := []struct {
		name           string
		setupContext   func(*http.Request) *http.Request
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "No user in context - returns 403",
			setupContext: func(r *http.Request) *http.Request {
				// No context modification - no user
				return r
			},
			expectedStatus: http.StatusForbidden,
			expectedBody:   "admin access required",
		},
		{
			name: "Non-admin user in context - returns 403",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "regularuser", false)
				return r.WithContext(ctx)
			},
			expectedStatus: http.StatusForbidden,
			expectedBody:   "admin access required",
		},
		{
			name: "Admin user in context - allows access",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "adminuser", true)
				return r.WithContext(ctx)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "admin access granted",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/resource", nil)
			req = tt.setupContext(req)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got '%s'", tt.expectedBody, w.Body.String())
			}
		})
	}
}

// ========================================
// TEST: VerifyUsernameOwnership
// ========================================
// Tests that VerifyUsernameOwnership correctly verifies that the authenticated user
// matches the username in the request body.

func TestVerifyUsernameOwnership(t *testing.T) {
	// Create a handler that should only be reached when ownership is verified
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ownership verified"))
	})

	handler := VerifyUsernameOwnership(nextHandler)

	tests := []struct {
		name           string
		setupContext   func(*http.Request) *http.Request
		body           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "No authenticated user - returns 401",
			setupContext: func(r *http.Request) *http.Request {
				return r
			},
			body:           `{"username": "someuser", "value": 100}`,
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   "authentication required",
		},
		{
			name: "Invalid JSON body - returns 400",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "testuser", false)
				return r.WithContext(ctx)
			},
			body:           `{invalid json`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "invalid JSON body",
		},
		{
			name: "Missing username field - returns 400",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "testuser", false)
				return r.WithContext(ctx)
			},
			body:           `{"value": 100}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "username field is required",
		},
		{
			name: "Empty username field - returns 400",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "testuser", false)
				return r.WithContext(ctx)
			},
			body:           `{"username": "", "value": 100}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "username field is required",
		},
		{
			name: "Username mismatch - returns 403",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "authenticateduser", false)
				return r.WithContext(ctx)
			},
			body:           `{"username": "differentuser", "value": 100}`,
			expectedStatus: http.StatusForbidden,
			expectedBody:   "you can only submit data for your own account",
		},
		{
			name: "Username matches - allows access",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "testuser", false)
				return r.WithContext(ctx)
			},
			body:           `{"username": "testuser", "value": 100}`,
			expectedStatus: http.StatusOK,
			expectedBody:   "ownership verified",
		},
		{
			name: "Admin user with matching username - allows access",
			setupContext: func(r *http.Request) *http.Request {
				ctx := authmodule.SetUserInContext(r.Context(), "adminuser", true)
				return r.WithContext(ctx)
			},
			body:           `{"username": "adminuser", "mode": "singleplayer", "value": 500}`,
			expectedStatus: http.StatusOK,
			expectedBody:   "ownership verified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/scores/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req = tt.setupContext(req)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got '%s'", tt.expectedBody, w.Body.String())
			}
		})
	}
}

// ========================================
// TEST: VerifyUsernameOwnership Body Preservation
// ========================================
// Tests that the request body is preserved and can be read by the next handler.

func TestVerifyUsernameOwnership_PreservesBody(t *testing.T) {
	originalBody := `{"username": "testuser", "mode": "singleplayer", "value": 999}`

	var receivedBody string
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read the body in the next handler
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		receivedBody = string(buf[:n])
		w.WriteHeader(http.StatusOK)
	})

	handler := VerifyUsernameOwnership(nextHandler)

	req := httptest.NewRequest(http.MethodPost, "/scores/", strings.NewReader(originalBody))
	req.Header.Set("Content-Type", "application/json")
	ctx := authmodule.SetUserInContext(req.Context(), "testuser", false)
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	// Check that the body was preserved
	if receivedBody != originalBody {
		t.Errorf("Body was not preserved. Expected '%s', got '%s'", originalBody, receivedBody)
	}
}

// ========================================
// TEST: SimpleAuthErrorHandler
// ========================================
// Tests that the SimpleAuthErrorHandler correctly formats error responses.

func TestSimpleAuthErrorHandler(t *testing.T) {
	handler := SimpleAuthErrorHandler{}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()

	testError := context.DeadlineExceeded // Just need any error
	handler.HandleAuthError(w, req, testError)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}

	if !strings.Contains(w.Body.String(), "authentication required") {
		t.Errorf("Expected body to contain 'authentication required', got '%s'", w.Body.String())
	}
}
