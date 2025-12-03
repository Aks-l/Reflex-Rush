package authmodule

import (
	"errors"
	"time"
)

// Configuration constants - modify these to customize behavior
// Note: These are constants and cannot be changed at runtime.
// If you need runtime configuration, modify them before compilation
// or use environment variables in your application.

// Token durations
const (
	// DefaultSessionDuration defines how long session tokens are valid
	// Default: 30 minutes
	DefaultSessionDuration = 30 * time.Minute

	// DefaultRefreshTokenDuration defines how long refresh tokens are valid
	// Default: 30 days
	DefaultRefreshTokenDuration = 30 * 24 * time.Hour
)

// Runtime configurable durations
var (
	// SessionDuration, can be changed before initializing AuthModule
	SessionDuration = DefaultSessionDuration

	// RefreshTokenDuration, can be changed before initializing AuthModule
	RefreshTokenDuration = DefaultRefreshTokenDuration
)

// Token generation settings
const (
	// TokenByteLength defines the number of random bytes for token generation
	// 32 bytes = 256 bits of entropy
	TokenByteLength = 32
)

// Cleanup settings
const (
	// CleanupInterval defines how often expired tokens are cleaned up
	// Default: 15 minutes for in-memory sessions
	CleanupInterval = 15 * time.Minute

	// RefreshTokenCleanupInterval defines cleanup interval for refresh tokens
	// Default: 1 hour for database tokens
	RefreshTokenCleanupInterval = 1 * time.Hour
)

// Error definitions - these match the error strings sent to clients
var (
	// ErrInvalidCredentials indicates username/password mismatch
	ErrInvalidCredentials = errors.New("invalid username or password")

	// ErrInvalidBody indicates malformed request body
	ErrInvalidBody = errors.New("invalid request body")

	// ErrSessionExpired indicates session token has expired
	ErrSessionExpired = errors.New("session token expired")

	// ErrRefreshExpired indicates refresh token has expired
	ErrRefreshExpired = errors.New("refresh token expired")

	// ErrInvalidRefresh indicates invalid or unknown refresh token
	ErrInvalidRefresh = errors.New("invalid refresh token")

	// ErrNoToken indicates no session token was provided
	ErrNoToken = errors.New("no session token provided")

	// ErrTokenGeneration indicates failure to generate secure random token
	ErrTokenGeneration = errors.New("failed to generate token")
	// ErrMethodNotAllowed indicates that the HTTP method used is not allowed
	ErrMethodNotAllowed = errors.New("method not allowed")
)

// Configuration helper functions

// SetSessionDuration allows changing session token duration before initialization
func SetSessionDuration(duration time.Duration) {
	SessionDuration = duration
}

// SetRefreshTokenDuration allows changing refresh token duration before initialization
func SetRefreshTokenDuration(duration time.Duration) {
	RefreshTokenDuration = duration
}

// GetSessionDuration returns the current session duration setting
func GetSessionDuration() time.Duration {
	return SessionDuration
}

// GetRefreshTokenDuration returns the current refresh token duration setting
func GetRefreshTokenDuration() time.Duration {
	return RefreshTokenDuration
}
