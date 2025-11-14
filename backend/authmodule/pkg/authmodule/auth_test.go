package authmodule

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestUserStore is a simple in-memory user store for testing
type TestUserStore struct {
	users map[string]struct {
		password string
		isAdmin  bool
	}
}

func NewTestUserStore() *TestUserStore {
	return &TestUserStore{
		users: map[string]struct {
			password string
			isAdmin  bool
		}{
			"testuser": {"testpass", false},
			"admin":    {"adminpass", true},
		},
	}
}

func (t *TestUserStore) Authenticate(username, password string) (*User, bool, error) {
	user, exists := t.users[username]
	if !exists || user.password != password {
		return nil, false, nil
	}
	return &User{Username: username}, user.isAdmin, nil
}

func (t *TestUserStore) GetUserInfo(username string) (bool, error) {
	user, exists := t.users[username]
	if !exists {
		return false, fmt.Errorf("user not found")
	}
	return user.isAdmin, nil
}

// setupTestAuthModule creates an auth module for testing
// Set dbConnectionString to test with real database, or "" for in-memory only
func setupTestAuthModule(t *testing.T, dbConnectionString string) *AuthModule {
	var refreshStore RefreshTokenStore

	if dbConnectionString != "" {
		// Test with real database
		db, err := sql.Open("mysql", dbConnectionString)
		if err != nil {
			t.Fatalf("Failed to connect to database: %v", err)
		}

		// Verify connection
		if err := db.Ping(); err != nil {
			t.Fatalf("Database ping failed: %v", err)
		}

		// Clean up test data
		db.Exec("DELETE FROM refresh_tokens WHERE username LIKE 'test%'")

		refreshStore = NewSQLRefreshTokenStore(db)
		t.Log("Using real database for refresh tokens")
	} else {
		// Use in-memory store
		refreshStore = NewInMemoryRefreshTokenStore()
		t.Log("Using in-memory store (no database)")
	}

	return &AuthModule{
		Sessions:      NewInMemorySessionStore(),
		RefreshTokens: refreshStore,
		Users:         NewTestUserStore(),
	}
}

// InMemoryRefreshTokenStore for testing without database
type InMemoryRefreshTokenStore struct {
	tokens map[string]struct {
		username  string
		expiresAt time.Time
	}
}

func NewInMemoryRefreshTokenStore() *InMemoryRefreshTokenStore {
	return &InMemoryRefreshTokenStore{
		tokens: make(map[string]struct {
			username  string
			expiresAt time.Time
		}),
	}
}

func (i *InMemoryRefreshTokenStore) Create(username string, expiresAt time.Time) (string, error) {
	token, err := generateToken()
	if err != nil {
		return "", err
	}
	i.tokens[token] = struct {
		username  string
		expiresAt time.Time
	}{username: username, expiresAt: expiresAt}
	return token, nil
}

func (i *InMemoryRefreshTokenStore) Get(token string) (string, time.Time, bool) {
	data, exists := i.tokens[token]
	if !exists {
		return "", time.Time{}, false
	}
	return data.username, data.expiresAt, true
}

func (i *InMemoryRefreshTokenStore) Delete(token string) error {
	delete(i.tokens, token)
	return nil
}

func (i *InMemoryRefreshTokenStore) Cleanup() error {
	return nil
}

// Test 1: Basic Login
func TestLogin(t *testing.T) {
	am := setupTestAuthModule(t, "")

	body := `{"username":"testuser","password":"testpass"}`
	req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
	w := httptest.NewRecorder()

	am.LoginHandler(w, req)

	if w.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp["sessionToken"] == nil {
		t.Fatal("Missing sessionToken in response")
	}
	if resp["refreshToken"] == nil {
		t.Fatal("Missing refreshToken in response")
	}
	if resp["username"] != "testuser" {
		t.Fatalf("Expected username 'testuser', got '%v'", resp["username"])
	}
	if resp["isAdmin"] != false {
		t.Fatalf("Expected isAdmin false, got %v", resp["isAdmin"])
	}

	t.Log("Login successful - tokens generated")
}

// Test 2: Invalid credentials
func TestLoginInvalidCredentials(t *testing.T) {
	am := setupTestAuthModule(t, "")

	body := `{"username":"testuser","password":"wrongpass"}`
	req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
	w := httptest.NewRecorder()

	am.LoginHandler(w, req)

	if w.Code != 401 {
		t.Fatalf("Expected 401, got %d", w.Code)
	}

	t.Log("Invalid credentials rejected")
}

// Test 3: Middleware authentication
func TestMiddlewareAuth(t *testing.T) {
	am := setupTestAuthModule(t, "")

	// Login first
	loginReq := httptest.NewRequest("POST", "/login", strings.NewReader(`{"username":"testuser","password":"testpass"}`))
	loginW := httptest.NewRecorder()
	am.LoginHandler(loginW, loginReq)

	var loginResp map[string]interface{}
	json.NewDecoder(loginW.Body).Decode(&loginResp)
	sessionToken := loginResp["sessionToken"].(string)

	// Test protected endpoint
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		username, isAdmin, ok := GetUserFromContext(r)
		if !ok {
			t.Fatal("User info not in context")
		}
		if username != "testuser" {
			t.Fatalf("Expected 'testuser', got '%s'", username)
		}
		if isAdmin != false {
			t.Fatalf("Expected isAdmin false, got %v", isAdmin)
		}

		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", sessionToken)
	w := httptest.NewRecorder()

	am.AuthMiddleware(protectedMux).ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}

	t.Log("Middleware validates session and populates context")
}

// Test 4: Middleware rejects missing token
func TestMiddlewareNoToken(t *testing.T) {
	am := setupTestAuthModule(t, "")

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		// Check for auth error
		if err, failed := GetAuthError(r); failed {
			w.WriteHeader(401)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	am.AuthMiddleware(protectedMux).ServeHTTP(w, req)

	if w.Code != 401 {
		t.Fatalf("Expected 401, got %d", w.Code)
	}

	t.Log("Middleware rejects missing token")
}

// Test 5: Token refresh
func TestRefresh(t *testing.T) {
	am := setupTestAuthModule(t, "")

	// Login first
	loginReq := httptest.NewRequest("POST", "/login", strings.NewReader(`{"username":"testuser","password":"testpass"}`))
	loginW := httptest.NewRecorder()
	am.LoginHandler(loginW, loginReq)

	var loginResp map[string]interface{}
	json.NewDecoder(loginW.Body).Decode(&loginResp)
	refreshToken := loginResp["refreshToken"].(string)

	// Test refresh
	refreshBody := fmt.Sprintf(`{"refreshToken":"%s"}`, refreshToken)
	refreshReq := httptest.NewRequest("POST", "/refresh", strings.NewReader(refreshBody))
	refreshW := httptest.NewRecorder()

	am.RefreshHandler(refreshW, refreshReq)

	if refreshW.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", refreshW.Code, refreshW.Body.String())
	}

	var refreshResp map[string]interface{}
	json.NewDecoder(refreshW.Body).Decode(&refreshResp)

	if refreshResp["sessionToken"] == nil {
		t.Fatal("Missing new sessionToken")
	}

	// Verify new session token works
	newSessionToken := refreshResp["sessionToken"].(string)
	testReq := httptest.NewRequest("GET", "/test", nil)
	testReq.Header.Set("Authorization", newSessionToken)
	testW := httptest.NewRecorder()

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	am.AuthMiddleware(protectedMux).ServeHTTP(testW, testReq)

	if testW.Code != 200 {
		t.Fatalf("New session token invalid: got %d", testW.Code)
	}

	t.Log("Token refresh works - new session token valid")
}

// Test 6: Logout
func TestLogout(t *testing.T) {
	am := setupTestAuthModule(t, "")

	// Login first
	loginReq := httptest.NewRequest("POST", "/login", strings.NewReader(`{"username":"testuser","password":"testpass"}`))
	loginW := httptest.NewRecorder()
	am.LoginHandler(loginW, loginReq)

	var loginResp map[string]interface{}
	json.NewDecoder(loginW.Body).Decode(&loginResp)
	sessionToken := loginResp["sessionToken"].(string)
	refreshToken := loginResp["refreshToken"].(string)

	// Logout
	logoutBody := fmt.Sprintf(`{"refreshToken":"%s"}`, refreshToken)
	logoutReq := httptest.NewRequest("POST", "/logout", strings.NewReader(logoutBody))
	logoutReq.Header.Set("Authorization", sessionToken)
	logoutW := httptest.NewRecorder()

	am.LogoutHandler(logoutW, logoutReq)

	if logoutW.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", logoutW.Code, logoutW.Body.String())
	}

	// Verify session token is invalid
	testReq := httptest.NewRequest("GET", "/test", nil)
	testReq.Header.Set("Authorization", sessionToken)
	testW := httptest.NewRecorder()

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		if _, failed := GetAuthError(r); failed {
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(200)
	})

	am.AuthMiddleware(protectedMux).ServeHTTP(testW, testReq)

	if testW.Code != 401 {
		t.Fatalf("Session token still valid after logout: got %d", testW.Code)
	}

	// Verify refresh token is invalid
	refreshBody := fmt.Sprintf(`{"refreshToken":"%s"}`, refreshToken)
	refreshReq := httptest.NewRequest("POST", "/refresh", strings.NewReader(refreshBody))
	refreshW := httptest.NewRecorder()

	am.RefreshHandler(refreshW, refreshReq)

	if refreshW.Code != 401 {
		t.Fatalf("Refresh token still valid after logout: got %d", refreshW.Code)
	}

	t.Log("Logout invalidates both tokens")
}
func TestAdminUser(t *testing.T) {
	am := setupTestAuthModule(t, "")

	body := `{"username":"admin","password":"adminpass"}`
	req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
	w := httptest.NewRecorder()

	am.LoginHandler(w, req)

	if w.Code != 200 {
		t.Fatalf("Expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["isAdmin"] != true {
		t.Fatalf("Expected isAdmin true, got %v", resp["isAdmin"])
	}

	sessionToken := resp["sessionToken"].(string)

	// Verify admin status in context
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		_, isAdmin, ok := GetUserFromContext(r)
		if !ok || !isAdmin {
			t.Fatal("Admin status not in context or wrong value")
		}
		w.WriteHeader(200)
	})

	testReq := httptest.NewRequest("GET", "/test", nil)
	testReq.Header.Set("Authorization", sessionToken)
	testW := httptest.NewRecorder()

	am.AuthMiddleware(protectedMux).ServeHTTP(testW, testReq)

	if testW.Code != 200 {
		t.Fatalf("Expected 200, got %d", testW.Code)
	}

	t.Log("Admin user authenticated correctly")
}

// TestWithDatabase - Run this test with a real database connection
// Usage: go test -v -run TestWithDatabase
// Set DB_CONNECTION environment variable: user:pass@tcp(host:port)/dbname
func TestWithDatabase(t *testing.T) {
	// Skip if no database connection string provided
	// Set this to your test database connection string
	dbConnection := "" // e.g., "testuser:testpass@tcp(localhost:3306)/testdb"

	if dbConnection == "" {
		t.Skip("Skipping database test - set dbConnection variable to run")
	}

	am := setupTestAuthModule(t, dbConnection)

	// Test login with database-backed refresh tokens
	body := `{"username":"testuser","password":"testpass"}`
	req := httptest.NewRequest("POST", "/login", strings.NewReader(body))
	w := httptest.NewRecorder()

	am.LoginHandler(w, req)

	if w.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	refreshToken := resp["refreshToken"].(string)

	// Test refresh with database
	refreshBody := fmt.Sprintf(`{"refreshToken":"%s"}`, refreshToken)
	refreshReq := httptest.NewRequest("POST", "/refresh", strings.NewReader(refreshBody))
	refreshW := httptest.NewRecorder()

	am.RefreshHandler(refreshW, refreshReq)

	if refreshW.Code != 200 {
		t.Fatalf("Expected 200, got %d: %s", refreshW.Code, refreshW.Body.String())
	}

	t.Log("Database integration works - refresh tokens stored and retrieved")
}

// CustomErrorHandler for testing - logs errors and returns custom format
type CustomErrorHandler struct {
	LoggedErrors []error
}

func (c *CustomErrorHandler) HandleAuthError(w http.ResponseWriter, r *http.Request, err error) {
	c.LoggedErrors = append(c.LoggedErrors, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden) // Different status code than default
	json.NewEncoder(w).Encode(map[string]string{
		"custom_error": err.Error(),
		"custom_field": "custom_value",
	})
}

func TestCustomErrorHandler(t *testing.T) {
	am := setupTestAuthModule(t, "")
	customHandler := &CustomErrorHandler{LoggedErrors: []error{}}

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	// Test with missing token - should trigger custom error handler
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	am.AuthMiddlewareWithErrorHandler(customHandler, protectedMux).ServeHTTP(w, req)

	// Verify custom error handler was called
	if w.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 (custom status), got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp["custom_error"] != ErrNoToken.Error() {
		t.Fatalf("Expected custom_error field with ErrNoToken, got '%s'", resp["custom_error"])
	}

	if resp["custom_field"] != "custom_value" {
		t.Fatalf("Expected custom_field, got '%s'", resp["custom_field"])
	}

	if len(customHandler.LoggedErrors) != 1 {
		t.Fatalf("Expected 1 logged error, got %d", len(customHandler.LoggedErrors))
	}

	if customHandler.LoggedErrors[0] != ErrNoToken {
		t.Fatalf("Expected ErrNoToken, got %v", customHandler.LoggedErrors[0])
	}

	t.Log("✓ Custom error handler works - custom status and format")
}

func TestCustomErrorHandlerWithExpiredSession(t *testing.T) {
	am := setupTestAuthModule(t, "")
	customHandler := &CustomErrorHandler{LoggedErrors: []error{}}

	// Login first
	loginReq := httptest.NewRequest("POST", "/login", strings.NewReader(`{"username":"testuser","password":"testpass"}`))
	loginW := httptest.NewRecorder()
	am.LoginHandler(loginW, loginReq)

	var loginResp map[string]interface{}
	json.NewDecoder(loginW.Body).Decode(&loginResp)
	sessionToken := loginResp["sessionToken"].(string)

	// Manually delete the session to simulate expiration
	am.Sessions.Delete(sessionToken)

	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", sessionToken)
	w := httptest.NewRecorder()

	am.AuthMiddlewareWithErrorHandler(customHandler, protectedMux).ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 (custom status), got %d", w.Code)
	}

	if len(customHandler.LoggedErrors) != 1 {
		t.Fatalf("Expected 1 logged error, got %d", len(customHandler.LoggedErrors))
	}

	if customHandler.LoggedErrors[0] != ErrSessionExpired {
		t.Fatalf("Expected ErrSessionExpired, got %v", customHandler.LoggedErrors[0])
	}

	t.Log("✓ Custom error handler receives expired session errors")
}
