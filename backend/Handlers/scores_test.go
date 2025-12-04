package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ========================================
// TEST: ProfileHandler HTTP Method Routing
// ========================================
// Tests that ProfileHandler correctly routes HTTP methods

func TestProfileHandler_MethodNotAllowed(t *testing.T) {
	// We can't easily mock sql.DB for ProfileHandler, so we test method routing
	// by checking that non-GET methods return 405

	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{
			name:           "POST returns 405",
			method:         http.MethodPost,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "PUT returns 405",
			method:         http.MethodPut,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "DELETE returns 405",
			method:         http.MethodDelete,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "PATCH returns 405",
			method:         http.MethodPatch,
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	// Create handler with nil DB - we're only testing method routing
	// The handler will fail on actual DB operations, but method check happens first
	handler := ProfileHandler(nil)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/profile/testuser/", nil)
			req.SetPathValue("username", "testuser")
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// ========================================
// TEST: ScoreHandler Input Validation
// ========================================
// Tests the score handler's input validation logic

func TestCreateScore_Validation(t *testing.T) {
	mockDB := &MockDB{}
	handler := ScoreHandlerWithExecutor(mockDB)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Missing username - returns 400",
			body:           `{"mode": "singleplayer", "value": 100}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "username and mode are required",
		},
		{
			name:           "Missing mode - returns 400",
			body:           `{"username": "testuser", "value": 100}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "username and mode are required",
		},
		{
			name:           "Negative value - returns 400",
			body:           `{"username": "testuser", "mode": "singleplayer", "value": -50}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "value must be non-negative",
		},
		{
			name:           "Invalid JSON - returns 400",
			body:           `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON body",
		},
		{
			name:           "Empty body - returns 400",
			body:           ``,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/scores/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedError) {
				t.Errorf("Expected error '%s' in body, got '%s'", tt.expectedError, w.Body.String())
			}
		})
	}
}

// ========================================
// TEST: ReadScore ID Validation
// ========================================
// Tests the score handler's ID parameter validation

func TestReadScore_IDValidation(t *testing.T) {
	mockDB := &MockDB{}
	handler := ScoreHandlerWithExecutor(mockDB)

	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Invalid ID (non-numeric) - returns 400",
			id:             "abc",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid id parameter",
		},
		{
			name:           "Invalid ID (decimal) - returns 400",
			id:             "123.45",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid id parameter",
		},
		{
			name:           "Invalid ID (negative) - returns 400",
			id:             "-5",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid id parameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/scores/"+tt.id+"/", nil)
			req.SetPathValue("id", tt.id)
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedError) {
				t.Errorf("Expected error '%s' in body, got '%s'", tt.expectedError, w.Body.String())
			}
		})
	}
}

// ========================================
// TEST: DeleteScore ID Validation
// ========================================
// Tests the delete score handler's ID parameter validation

func TestDeleteScore_IDValidation(t *testing.T) {
	mockDB := &MockDB{}
	handler := ScoreHandlerWithExecutor(mockDB)

	tests := []struct {
		name           string
		id             string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Missing ID - returns 400",
			id:             "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "id query parameter required",
		},
		{
			name:           "Invalid ID (non-numeric) - returns 400",
			id:             "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid id parameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/scores/"+tt.id, nil)
			if tt.id != "" {
				req.SetPathValue("id", tt.id)
			}
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedError) {
				t.Errorf("Expected error '%s' in body, got '%s'", tt.expectedError, w.Body.String())
			}
		})
	}
}

// ========================================
// TEST: UpdateScore Input Validation
// ========================================
// Tests the update score handler's input validation

func TestUpdateScore_Validation(t *testing.T) {
	mockDB := &MockDB{}
	handler := ScoreHandlerWithExecutor(mockDB)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Invalid JSON - returns 400",
			body:           `{not valid json}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON body",
		},
		{
			name:           "Empty body - returns 400",
			body:           ``,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid JSON body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/scores/?id=1", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if !strings.Contains(w.Body.String(), tt.expectedError) {
				t.Errorf("Expected error '%s' in body, got '%s'", tt.expectedError, w.Body.String())
			}
		})
	}
}
