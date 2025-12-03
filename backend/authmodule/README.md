# authmodule

**Reusable Go authentication module with dual-token authentication**

Session tokens (15 min, in-memory) + refresh tokens (30 days, database-backed) with automatic token rotation. Includes clients for Godot and JavaScript.

## Project Structure

```
authmodule/
├── pkg/
│   └── authmodule/              Core authentication module
│       ├── auth.go              Main authentication logic
│       ├── config.go            Configuration constants and errors
│       ├── models.go            Data models and interfaces
│       ├── session.go           Session and refresh token stores
│       ├── handlers.go          HTTP handlers
│       ├── middleware.go        Authentication middleware
│       └── auth_test.go         Comprehensive tests
├── clients/
│   ├── auth-client.js           JavaScript/Web client
│   └── AuthClient.gd            Godot/GDScript client
├── README.md                    This file
├── INTEGRATION_GUIDE.md         Step-by-step integration guide
└── go.mod                       Module definition
```

## Features

- **Dual-token system**: Fast session tokens + persistent refresh tokens
- **Token rotation**: Automatic refresh token rotation on each refresh for enhanced security
- **Pluggable storage**: Interfaces for sessions, refresh tokens, and users
- **Production-ready**: Secure token generation, automatic cleanup, thread-safe
- **Configurable**: Centralized configuration in config.go
- **Client libraries**: Godot (mobile/desktop) and JavaScript (web) with auto-refresh

## Quick Start

See INTEGRATION_GUIDE.md for complete step-by-step instructions.

### 1. Database Setup

```sql
CREATE TABLE refresh_tokens (
    token VARCHAR(255) PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    INDEX idx_expires (expires_at)
);

-- Optional: Only needed if using DBSessionStore instead of InMemorySessionStore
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

### 2. Implement UserStore Interface

```go
import "yourproject/authmodule/pkg/authmodule"

type MyUserStore struct {
    DB *sql.DB
}

func (u *MyUserStore) Authenticate(username, password string) (*authmodule.User, bool, error) {
    // Verify credentials against your user database with bcrypt
    // See INTEGRATION_GUIDE.md for complete implementation example
}

func (u *MyUserStore) GetUserInfo(username string) (bool, error) {
    // Return user's admin status
}
```

### 3. Initialize Module

```go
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

// Register endpoints
http.HandleFunc("/auth/login", auth.LoginHandler)
http.HandleFunc("/auth/refresh", auth.RefreshHandler)
http.HandleFunc("/auth/logout", auth.LogoutHandler)

// Protect routes
http.Handle("/api/", auth.AuthMiddleware(apiHandler))
```

### 4. Access User in Handlers

```go
func apiHandler(w http.ResponseWriter, r *http.Request) {
    username, isAdmin, ok := authmodule.GetUserFromContext(r)
    if !ok {
        http.Error(w, "Unauthorized", 401)
        return
    }
    // Your business logic...
}
```

## Configuration

All configuration is centralized in `pkg/authmodule/config.go`. Customize before initializing:

```go
// Change token durations
authmodule.SetSessionDuration(30 * time.Minute)
authmodule.SetRefreshTokenDuration(7 * 24 * time.Hour)
```

Available settings:
- `SessionDuration` - Session token lifetime (default: 15 minutes)
- `RefreshTokenDuration` - Refresh token lifetime (default: 30 days)  
- `TokenByteLength` - Token entropy in bytes (default: 32)
- `CleanupInterval` - Session cleanup frequency (default: 10 minutes)
- `RefreshTokenCleanupInterval` - Refresh token cleanup (default: 1 hour)

All error messages are also defined in `config.go` for easy customization.

## API

### Core Functions (Return Errors)

```go
resp, err := auth.Login(r.Body)           // Login user
resp, err := auth.Refresh(r.Body)         // Refresh session
err := auth.Logout(token, r.Body)         // Logout user
session, err := auth.ValidateSession(token) // Validate token
```

**Errors**: `ErrInvalidCredentials`, `ErrSessionExpired`, `ErrRefreshExpired`, `ErrInvalidRefresh`, `ErrNoToken`, `ErrInvalidBody`

### HTTP Handlers

```go
auth.LoginHandler(w, r)    // POST /login
auth.RefreshHandler(w, r)  // POST /refresh
auth.LogoutHandler(w, r)   // POST /logout
```

### Middleware

```go
// Option 1: Check errors in your handlers
http.Handle("/api/", auth.AuthMiddleware(handler))

// Option 2: Custom error handler (implements AuthErrorHandler interface)
http.Handle("/api/", auth.AuthMiddlewareWithErrorHandler(errorHandler, handler))
```

### Context Helpers

```go
username, isAdmin, ok := authmodule.GetUserFromContext(r)
err, failed := authmodule.GetAuthError(r)
```

## Client Libraries

### Godot Client

```gdscript
# Setup in Project Settings → Autoload
# res://scripts/AuthClient.gd as singleton "Auth"

# Login
var result = await Auth.login(username, password)

# Make authenticated requests (auto-refresh)
var [data, error] = await Auth.fetch("/api/data", HTTPClient.METHOD_GET)
**Error constants**: Match Go exactly (`ERR_SESSION_EXPIRED`, `ERR_REFRESH_TOKEN_EXPIRED`, etc.)

### JavaScript Client

See `clients/auth-client.js`

```javascript
// Initialize
const auth = new AuthClient('http://localhost:8080/auth');

// Login
await auth.login(username, password);

// Make authenticated requests (auto-refresh)
const response = await auth.fetch('/api/data');
const data = await response.json();

// Logout
await auth.logout();
```

**Error constants**: `AuthClient.ERRORS.SESSION_EXPIRED`, `AuthClient.ERRORS.REFRESH_TOKEN_EXPIRED`, etc.

## Storage Options

- `NewInMemorySessionStore()` - Fast, sessions lost on restart (recommended)
- `NewDBSessionStore(db)` - Persistent sessions across restarts (requires sessions table)
- `NewSQLRefreshTokenStore(db)` - Database refresh tokens (always use this)

## Token Rotation

Refresh tokens are automatically rotated on each refresh for enhanced security. When a client refreshes their session:
1. Old refresh token is deleted from database
2. New refresh token is generated
3. Both new session token and new refresh token are returned

This prevents replay attacks and limits the window of opportunity if a refresh token is compromised.

## Testing

```bash
cd pkg/authmodule
go test -v
```

All tests pass with in-memory stores (no database required for testing).

## Logging

Enable logging to monitor authentication events:

```go
import "log"
import "os"

authmodule.Logger = log.New(os.Stdout, "[AUTH] ", log.LstdFlags)
```

## Documentation

- **INTEGRATION_GUIDE.md** - Detailed step-by-step integration instructions with complete UserStore example

Logs include:
- Login/logout/refresh successes and failures
- Invalid credentials attempts
- Token generation failures
- Database errors
- Cleanup operations

## Security Considerations

**Implemented:**
-  Cryptographically secure token generation (crypto/rand, 32 bytes)
-  Automatic token cleanup (expired tokens removed periodically)
-  Thread-safe operations (mutex protection)
-  SQL injection protection (prepared statements)

**Not included (implement as needed):**
-  Rate limiting on login endpoint (recommend: golang.org/x/time/rate)
-  CORS headers (set in your HTTP handlers)
-  HTTPS enforcement (configure at server/reverse proxy level)
-  Password hashing (implement in your UserStore.Authenticate)

## Testing

```bash
cd authmodule
go test -v
```

All tests use in-memory stores, no database required.

## Files

```
authmodule/
├── auth.go          # Core authentication logic
├── handlers.go      # HTTP wrappers
├── middleware.go    # Auth middleware
├── session.go       # Storage implementations
├── user.go          # UserStore interface
├── auth_test.go     # Tests
├── AuthClient.gd    # Godot client
├── auth-client.js   # JavaScript client
└── README.md        # This file
```

## Configuration

Adjust token lifetimes in `auth.go`:
- `SessionDuration = 15 * time.Minute`
- `RefreshTokenDuration = 30 * 24 * time.Hour`

## License

MIT
