package handlers

import (
	models "backend-API/Models"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ========================================
// TEST: parseLeaderboardParams - Partition Testing
// ========================================
// This function has multiple input partitions to test:
// 1. Valid inputs with all required parameters
// 2. Valid inputs with optional parameters (cursor, limit, username)
// 3. Invalid mode values
// 4. Invalid period values
// 5. Invalid cursor values (non-numeric)
// 6. Limit boundary conditions (default, min, max, out of range)
// 7. Missing required parameters
// 8. Friends period (special case, no mode validation)
func TestParseLeaderboardParams(t *testing.T) {
	tests := []struct {
		name         string
		setupRequest func() *http.Request
		expectError  bool
		checkResult  func(*testing.T, *models.LeaderboardParams)
	}{
		{
			name: "Valid parameters - dailyscores with singleplayer mode",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Mode != "singleplayer" {
					t.Errorf("Expected mode 'singleplayer', got '%s'", p.Mode)
				}
				if p.Period != "dailyscores" {
					t.Errorf("Expected period 'dailyscores', got '%s'", p.Period)
				}
				if p.Limit != 20 {
					t.Errorf("Expected default limit 20, got %d", p.Limit)
				}
				if p.Cursor.Valid {
					t.Errorf("Expected cursor to be invalid (NULL), but it was valid")
				}
			},
		},
		{
			name: "Valid parameters - monthlyscores with multiplayer mode",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/monthlyscores?mode=multiplayer", nil)
				req.SetPathValue("period", "monthlyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Mode != "multiplayer" {
					t.Errorf("Expected mode 'multiplayer', got '%s'", p.Mode)
				}
				if p.Period != "monthlyscores" {
					t.Errorf("Expected period 'monthlyscores', got '%s'", p.Period)
				}
			},
		},
		{
			name: "Valid parameters - yearlyscores with custom mode",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/yearlyscores?mode=custom", nil)
				req.SetPathValue("period", "yearlyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Mode != "custom" {
					t.Errorf("Expected mode 'custom', got '%s'", p.Mode)
				}
				if p.Period != "yearlyscores" {
					t.Errorf("Expected period 'yearlyscores', got '%s'", p.Period)
				}
			},
		},
		{
			name: "Valid parameters with cursor",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=100", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if !p.Cursor.Valid {
					t.Errorf("Expected cursor to be valid")
				}
				if p.Cursor.Int64 != 100 {
					t.Errorf("Expected cursor 100, got %d", p.Cursor.Int64)
				}
			},
		},
		{
			name: "Valid parameters with custom limit",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=50", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 50 {
					t.Errorf("Expected limit 50, got %d", p.Limit)
				}
			},
		},
		{
			name: "Valid parameters with username filter",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&username=testuser", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Username != "testuser" {
					t.Errorf("Expected username 'testuser', got '%s'", p.Username)
				}
			},
		},
		{
			name: "Limit boundary - maximum 100",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=100", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 100 {
					t.Errorf("Expected limit 100, got %d", p.Limit)
				}
			},
		},
		{
			name: "Limit boundary - exceeds maximum, clamped to 100",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=200", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 100 {
					t.Errorf("Expected limit clamped to 100, got %d", p.Limit)
				}
			},
		},
		{
			name: "Limit boundary - minimum 1",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=1", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 1 {
					t.Errorf("Expected limit 1, got %d", p.Limit)
				}
			},
		},
		{
			name: "Limit boundary - zero defaults to 20",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=0", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 20 {
					t.Errorf("Expected limit to default to 20 for zero, got %d", p.Limit)
				}
			},
		},
		{
			name: "Limit boundary - negative defaults to 20",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=-10", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 20 {
					t.Errorf("Expected limit to default to 20 for negative, got %d", p.Limit)
				}
			},
		},
		{
			name: "Invalid mode - empty string",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid mode - unknown value",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=invalid", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid mode - missing parameter",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid period - empty string",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/?mode=singleplayer", nil)
				req.SetPathValue("period", "")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid period - unknown value",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/invalid?mode=singleplayer", nil)
				req.SetPathValue("period", "invalid")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid cursor - non-numeric string",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=abc", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid cursor - decimal number",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=123.45", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: true,
		},
		{
			name: "Invalid limit - non-numeric string",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&limit=abc", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false, // Invalid limit is ignored, defaults to 20
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Limit != 20 {
					t.Errorf("Expected default limit 20 for invalid limit string, got %d", p.Limit)
				}
			},
		},
		{
			name: "Friends period - no mode validation required",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/friends?username=testuser", nil)
				req.SetPathValue("period", "friends")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Period != "friends" {
					t.Errorf("Expected period 'friends', got '%s'", p.Period)
				}
				// Mode can be empty for friends
			},
		},
		{
			name: "Friends period - with empty mode (allowed)",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/friends?mode=&username=testuser", nil)
				req.SetPathValue("period", "friends")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Period != "friends" {
					t.Errorf("Expected period 'friends', got '%s'", p.Period)
				}
			},
		},
		{
			name: "All optional parameters provided",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=500&limit=75&username=player1", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if p.Mode != "singleplayer" {
					t.Errorf("Expected mode 'singleplayer', got '%s'", p.Mode)
				}
				if p.Period != "dailyscores" {
					t.Errorf("Expected period 'dailyscores', got '%s'", p.Period)
				}
				if !p.Cursor.Valid || p.Cursor.Int64 != 500 {
					t.Errorf("Expected cursor 500, got %v", p.Cursor)
				}
				if p.Limit != 75 {
					t.Errorf("Expected limit 75, got %d", p.Limit)
				}
				if p.Username != "player1" {
					t.Errorf("Expected username 'player1', got '%s'", p.Username)
				}
			},
		},
		{
			name: "Cursor with negative value",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=-100", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if !p.Cursor.Valid {
					t.Errorf("Expected cursor to be valid")
				}
				if p.Cursor.Int64 != -100 {
					t.Errorf("Expected cursor -100, got %d", p.Cursor.Int64)
				}
			},
		},
		{
			name: "Cursor with very large value",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, "/leaderboard/dailyscores?mode=singleplayer&cursor=9223372036854775807", nil)
				req.SetPathValue("period", "dailyscores")
				return req
			},
			expectError: false,
			checkResult: func(t *testing.T, p *models.LeaderboardParams) {
				if !p.Cursor.Valid {
					t.Errorf("Expected cursor to be valid")
				}
				if p.Cursor.Int64 != 9223372036854775807 {
					t.Errorf("Expected cursor max int64, got %d", p.Cursor.Int64)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupRequest()
			result, err := parseLeaderboardParams(req)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result == nil {
					t.Fatalf("Expected result but got nil")
				}
				if tt.checkResult != nil {
					tt.checkResult(t, result)
				}
			}
		})
	}
}

// ========================================
// TEST: LeaderboardHandler - HTTP Method Routing
// ========================================
// Tests that LeaderboardHandler correctly routes HTTP methods and returns 405 for unsupported methods
func TestLeaderboardHandler_MethodNotAllowed(t *testing.T) {
	mockDB := &sql.DB{}
	handler := LeaderboardHandler(mockDB)

	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		t.Run(method+" returns 405", func(t *testing.T) {
			req := httptest.NewRequest(method, "/leaderboard/dailyscores?mode=singleplayer", nil)
			req.SetPathValue("period", "dailyscores")
			w := httptest.NewRecorder()

			handler(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
			}
		})
	}
}
