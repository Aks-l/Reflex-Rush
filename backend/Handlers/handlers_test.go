package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ========================================
// TEST: validateID - ID Parsing and Validation
// ========================================
// Tests the validateID function which parses string IDs and validates them.
// This function has business logic for input validation and error handling.
func TestValidateID(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectedID  int64
	}{
		{
			name:        "Valid positive ID",
			input:       "123",
			expectError: false,
			expectedID:  123,
		},
		{
			name:        "Empty string",
			input:       "",
			expectError: true,
		},
		{
			name:        "Non-numeric string",
			input:       "abc",
			expectError: true,
		},
		{
			name:        "Negative integer",
			input:       "-5",
			expectError: true,
		},
		{
			name:        "Zero",
			input:       "0",
			expectError: true,
		},
		{
			name:        "Very large integer",
			input:       "9223372036854775807",
			expectError: false,
			expectedID:  9223372036854775807,
		},
		{
			name:        "Decimal number",
			input:       "123.45",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateID(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none for input '%s'", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input '%s': %v", tt.input, err)
				}
				if result != tt.expectedID {
					t.Errorf("Expected ID %d, got %d", tt.expectedID, result)
				}
			}
		})
	}
}

// ========================================
// TEST: Handler HTTP Method Routing
// ========================================
// Tests that handlers correctly route HTTP methods and return 405 for unsupported methods.
// This tests business logic for request routing.
func TestScoreHandler_Routing(t *testing.T) {
	mockDB := &MockDB{}
	handler := ScoreHandlerWithExecutor(mockDB)
	t.Run("POST routes to createScore", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/scores", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("POST should not return 405")
		}
	})

	t.Run("GET without ID routes to readAllScores", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/scores", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("GET should not return 405")
		}
	})

	t.Run("PUT routes to updateScore", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/scores?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("PUT should not return 405")
		}
	})

	t.Run("DELETE routes to deleteScore", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/scores?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("DELETE should not return 405")
		}
	})

	t.Run("PATCH returns method not allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/scores", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected 405, got %d", w.Code)
		}
	})
}

// ========================================
// TEST: UserHandler HTTP Method Routing
// ========================================
// Tests that UserHandler correctly routes HTTP methods and returns 405 for unsupported methods.
func TestUserHandler_Routing(t *testing.T) {
	mockDB := &MockDB{}
	handler := UserHandlerWithExecutor(mockDB)

	t.Run("GET routes to getUserHandler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("GET should not return 405")
		}
	})

	t.Run("POST routes to postUserHandler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/users", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("POST should not return 405")
		}
	})

	t.Run("PUT routes to putUserHandler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/users?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("PUT should not return 405")
		}
	})

	t.Run("PATCH routes to patchUserHandler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/users?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("PATCH should not return 405")
		}
	})

	t.Run("DELETE routes to deleteUserHandler", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/users?id=1", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code == http.StatusMethodNotAllowed {
			t.Error("DELETE should not return 405")
		}
	})

	t.Run("Unsupported method returns 405", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/users", nil)
		w := httptest.NewRecorder()
		handler(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected 405, got %d", w.Code)
		}
	})
}
