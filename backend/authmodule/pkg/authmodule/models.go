package authmodule

import "time"

// Request/Response models for API endpoints

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	SessionToken     string `json:"sessionToken"`
	RefreshToken     string `json:"refreshToken"`
	SessionExpiresAt int64  `json:"sessionExpiresAt"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt"`
	Username         string `json:"username"`
	IsAdmin          bool   `json:"isAdmin"`
}

// RefreshRequest represents the refresh token request payload
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// RefreshResponse represents the refresh token response
type RefreshResponse struct {
	SessionToken     string `json:"sessionToken"`
	RefreshToken     string `json:"refreshToken"`
	SessionExpiresAt int64  `json:"sessionExpiresAt"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt"`
}

// LogoutRequest represents the logout request payload
type LogoutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Domain models

// User represents an authenticated user
type User struct {
	Username string
	IsAdmin  bool
}

// Session represents an authenticated user session
type Session struct {
	Username     string
	IsAdmin      bool
	CreatedAt    time.Time
	ExpiresAt    time.Time
	RefreshToken string
}

// IsExpired checks if the session has expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// Interface definitions

// UserStore defines the interface for user authentication and information retrieval
type UserStore interface {
	// Authenticate verifies username and password, returning user info and admin status
	Authenticate(username, password string) (user *User, isAdmin bool, err error)

	// GetUserInfo retrieves admin status for an existing user
	GetUserInfo(username string) (isAdmin bool, err error)
}

// SessionStore defines the interface for session storage implementations
type SessionStore interface {
	Create(session *Session) (token string, err error)
	Get(token string) (*Session, bool)
	Delete(token string) error
	Cleanup()
}

// RefreshTokenStore defines the interface for refresh token storage
type RefreshTokenStore interface {
	Create(username string, expiresAt time.Time) (token string, err error)
	Get(token string) (username string, expiresAt time.Time, found bool)
	Delete(token string) error
	Cleanup() error
}
