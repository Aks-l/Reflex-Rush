# authmodule Integration Guide

Quick guide to integrate this authentication module into your existing project.

## What You Get
- Session tokens (15 min, in-memory) + Refresh tokens (30 days, database)
- Automatic token refresh handling
- Secure, production-ready authentication

---

## Backend Integration (Go)

### Step 1: Copy the authmodule folder
```bash
cp -r authmodule /path/to/your/project/
```

### Step 2: Create the database table
```sql
CREATE TABLE refresh_tokens (
    token VARCHAR(255) PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    INDEX idx_expires (expires_at)
);

-- Optional: Only if using DBSessionStore instead of InMemorySessionStore
CREATE TABLE sessions (
    token VARCHAR(255) PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    is_admin BOOLEAN NOT NULL,
    created_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    refresh_token VARCHAR(255),
    INDEX idx_expires (expires_at)
);
```

### Step 3: Implement UserStore interface
```go
type MyUserStore struct {
    DB *sql.DB
}

// Authenticate verifies username/password and returns user info
func (u *MyUserStore) Authenticate(username, password string) (*authmodule.User, bool, error) {
    var hashedPassword string
    var isAdmin bool
    err := u.DB.QueryRow("SELECT password, is_admin FROM users WHERE username = ?", username).
        Scan(&hashedPassword, &isAdmin)
    if err != nil {
        return nil, false, err
    }
    
    // Verify password (use bcrypt or similar)
    if !checkPasswordHash(password, hashedPassword) {
        return nil, false, errors.New("invalid password")
    }
    
    return &authmodule.User{Username: username, IsAdmin: isAdmin}, isAdmin, nil
}

// GetUserInfo returns user's admin status
func (u *MyUserStore) GetUserInfo(username string) (bool, error) {
    var isAdmin bool
    err := u.DB.QueryRow("SELECT is_admin FROM users WHERE username = ?", username).
        Scan(&isAdmin)
    return isAdmin, err
}
```

### Step 4: Initialize and register handlers
```go
import "yourproject/authmodule"
import "log"
import "os"

func main() {
    db, _ := sql.Open("mysql", "connection_string")
    
    // Set up auth module
    sessionStore := authmodule.NewInMemorySessionStore()
    refreshStore := authmodule.NewSQLRefreshTokenStore(db)
    userStore := &MyUserStore{DB: db}
    
    auth := &authmodule.AuthModule{
        Sessions:      sessionStore,
        RefreshTokens: refreshStore,
        Users:         userStore,
    }
    
    // Enable logging
    authmodule.Logger = log.New(os.Stdout, "[AUTH] ", log.LstdFlags)
    
    // Register auth endpoints
    http.HandleFunc("/auth/login", auth.LoginHandler)
    http.HandleFunc("/auth/refresh", auth.RefreshHandler)
    http.HandleFunc("/auth/logout", auth.LogoutHandler)
    
    // Protect your existing routes
    protectedRoutes := http.NewServeMux()
    protectedRoutes.HandleFunc("/api/data", yourDataHandler)
    protectedRoutes.HandleFunc("/api/users", yourUsersHandler)
    http.Handle("/api/", auth.AuthMiddleware(protectedRoutes))
    
    http.ListenAndServe(":8080", nil)
}
```

### Step 5: Use authentication in your handlers
```go
func yourDataHandler(w http.ResponseWriter, r *http.Request) {
    // Get authenticated user info
    username, isAdmin, ok := authmodule.GetUserFromContext(r)
    if !ok {
        http.Error(w, "Unauthorized", 401)
        return
    }
    
    // Use username and isAdmin in your logic
    fmt.Fprintf(w, "Hello %s, admin: %v", username, isAdmin)
}
```

---

## Frontend Integration (Godot 4.5 / GDScript)

### Step 1: Copy AuthClient.gd to your Godot project
```bash
cp authmodule/AuthClient.gd /path/to/your/godot/project/scripts/
```

Or create it as an Autoload singleton in Godot:
1. Copy `AuthClient.gd` to `res://scripts/AuthClient.gd`
2. Go to Project → Project Settings → Autoload
3. Add `AuthClient.gd` as a singleton (name: `Auth`)

### Step 2: Configure the base URL
```gdscript
# In AuthClient.gd or when initializing
Auth.base_url = "http://your-api-server.com/auth"
# For Android development: Use your local IP, not localhost
# Auth.base_url = "http://192.168.1.100:8080/auth"
```

### Step 3: Update your login scene
```gdscript
# LoginScreen.gd
extends Control

@onready var username_input = $VBoxContainer/UsernameLineEdit
@onready var password_input = $VBoxContainer/PasswordLineEdit
@onready var login_button = $VBoxContainer/LoginButton
@onready var error_label = $VBoxContainer/ErrorLabel

func _on_login_button_pressed():
	login_button.disabled = true
	error_label.text = "Logging in..."
	
	var username = username_input.text
	var password = password_input.text
	
	var result = await Auth.login(username, password)
	
	if result.has("error"):
		error_label.text = "Login failed: " + result.error
		login_button.disabled = false
	else:
		# Success! Go to main screen
		get_tree().change_scene_to_file("res://scenes/MainScreen.tscn")
```

### Step 4: Make authenticated API calls
```gdscript
# MainScreen.gd or any game scene
extends Control

func _ready():
	load_user_data()

func load_user_data():
	# Automatically handles token refresh!
	var result = await Auth.fetch("http://your-api-server.com/api/user-data")
	var data = result[0]
	var error = result[1]
	
	if error:
		if error.code == "REFRESH_TOKEN_EXPIRED":
			# Redirect to login
			get_tree().change_scene_to_file("res://scenes/LoginScreen.tscn")
		else:
			print("Error: ", error.error)
		return
	
	# Use the data
	print("User data: ", data)

func save_game_progress(score: int):
	var body = JSON.stringify({"score": score, "level": 5})
	var result = await Auth.fetch(
		"http://your-api-server.com/api/save-progress",
		HTTPClient.METHOD_POST,
		body
	)
	
	var data = result[0]
	var error = result[1]
	
	if error:
		print("Failed to save: ", error.error)
	else:
		print("Progress saved!")
```

### Step 5: Add logout functionality
```gdscript
func _on_logout_button_pressed():
	await Auth.logout()
	get_tree().change_scene_to_file("res://scenes/LoginScreen.tscn")
```

### Step 6: Handle app resume (Android)
```gdscript
# In your main scene or autoload
func _notification(what):
	if what == NOTIFICATION_APPLICATION_RESUMED:
		# Check if tokens are still valid when app resumes
		if Auth.is_refresh_token_expired():
			get_tree().change_scene_to_file("res://scenes/LoginScreen.tscn")
```

---

## Android-Specific Configuration

### Enable network permissions
Add to `android/build/AndroidManifest.xml`:
```xml
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />
```

### SSL/TLS for production
```gdscript
# For HTTPS, ensure your certificate is valid
# Or add certificate verification in AuthClient.gd:
http_request.use_tls = true
```

### Handle network connectivity
```gdscript
func check_connectivity():
	if not OS.has_feature("network"):
		show_error("No network connection")
		return false
	return true

func load_data():
	if not check_connectivity():
		return
	var result = await Auth.fetch("http://api.example.com/data")
	# ...
```

---

## Frontend Integration (JavaScript)

### Step 1: Copy auth-client.js to your frontend
```bash
cp authmodule/auth-client.js /path/to/your/frontend/
```

### Step 2: Initialize the auth client
```javascript
import AuthClient from './auth-client.js';

const auth = new AuthClient('http://localhost:8080/auth');
```

### Step 3: Update your login form
```javascript
async function handleLogin(username, password) {
    try {
        await auth.login(username, password);
        // Redirect to dashboard
        window.location.href = '/dashboard';
    } catch (error) {
        alert('Login failed: ' + error.message);
    }
}
```

### Step 4: Update all API calls to use auth.fetch()
**Before:**
```javascript
const response = await fetch('/api/data');
const data = await response.json();
```

**After:**
```javascript
const response = await auth.fetch('/api/data');
const data = await response.json();
// Automatically handles token refresh!
```

### Step 5: Add logout functionality
```javascript
async function handleLogout() {
    await auth.logout();
    // Automatically redirects to /login
}
```

---

## That's It!

### What happens automatically:
✅ Session tokens auto-refresh when expired  
✅ Redirects to login when refresh token expires  
✅ All tokens stored securely with expiration tracking  
✅ Protected routes require valid session  
✅ No password re-entry for 30 days  

### Testing the flow:
1. Login → Get both tokens
2. Make API calls for 15 minutes → Works fine
3. After 15 minutes → Token auto-refreshes, request succeeds
4. After 30 days → Redirected to login
5. Logout → All tokens deleted

---

## Customization Options

### Change token lifetimes
In `authmodule/auth.go`:
```go
const (
    SessionDuration      = 15 * time.Minute  // Change to 1 * time.Hour
    RefreshTokenDuration = 30 * 24 * time.Hour  // Change to 7 * 24 * time.Hour
)
```

### Use database sessions (multi-server setup)
```go
// Instead of:
sessionStore := authmodule.NewInMemorySessionStore()

// Use:
sessionStore := authmodule.NewDBSessionStore(db)  // Requires sessions table
```

---

## Application-Level Configuration

These should be implemented in your application code that uses the module, not in the module itself:

### Rate limiting (recommended)
Wrap the auth handlers in your own middleware:
```go
import "golang.org/x/time/rate"

var loginLimiter = rate.NewLimiter(5, 10) // 5 requests/sec, burst of 10

func rateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !loginLimiter.Allow() {
            http.Error(w, "Too many requests", http.StatusTooManyRequests)
            return
        }
        next(w, r)
    }
}

// Apply rate limiting
http.HandleFunc("/auth/login", rateLimitMiddleware(auth.LoginHandler))
```

### CORS support (if needed for web clients)
Use a CORS middleware library or add headers in your server setup:
```go
import "github.com/rs/cors"

handler := cors.New(cors.Options{
    AllowedOrigins: []string{"http://localhost:3000"},
    AllowedMethods: []string{"GET", "POST", "OPTIONS"},
    AllowedHeaders: []string{"Authorization", "Content-Type"},
    AllowCredentials: true,
}).Handler(http.DefaultServeMux)

http.ListenAndServe(":8080", handler)
```

---

## Security Checklist

✅ **Included in module:**
- Cryptographically secure tokens (crypto/rand, 32 bytes)
- Automatic token cleanup
- Thread-safe operations
- SQL injection protection (prepared statements)
- Logging of auth events

⚠️ **You need to implement:**
- Password hashing in UserStore.Authenticate (use bcrypt)
- HTTPS enforcement (configure at reverse proxy/server level)
- Rate limiting on login endpoint (see example above)
- CORS headers (if needed for web clients)
- Input validation on username/password fields

---

## Troubleshooting

**401 Unauthorized immediately after login**
- Check that frontend is storing tokens correctly
- Verify Authorization header is being sent

**Token refresh not working**
- Ensure refresh_tokens table exists
- Check database connection
- Verify refresh token expiration time

**Can't access protected routes**
- Make sure you're using `auth.fetch()` not regular `fetch()`
- Check that routes are wrapped with `AuthMiddleware`

---

For more details, see `README.md`
