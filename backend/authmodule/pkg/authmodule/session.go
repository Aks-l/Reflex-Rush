package authmodule

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"sync"
	"time"
)

// generateToken creates a cryptographically secure random token
// encoded in URL-safe base64
//
// Possible errors:
//  - ErrTokenGeneration: if token generation fails
// Example usage:
//  token, err := generateToken()
func generateToken() (string, error) {
	b := make([]byte, TokenByteLength)
	if _, err := rand.Read(b); err != nil {
		return "", ErrTokenGeneration
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// SQLRefreshTokenStore implements RefreshTokenStore using SQL database
type SQLRefreshTokenStore struct {
	db *sql.DB
}

// NewSQLRefreshTokenStore creates a new SQLRefreshTokenStore with automatic cleanup
// Example usage:
//  store := NewSQLRefreshTokenStore(db)
func NewSQLRefreshTokenStore(db *sql.DB) *SQLRefreshTokenStore {
	store := &SQLRefreshTokenStore{db: db}
	go store.startCleanup()
	return store
}

// startCleanup runs periodic cleanup of expired tokens
func (s *SQLRefreshTokenStore) startCleanup() {
	ticker := time.NewTicker(RefreshTokenCleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		s.Cleanup()
	}
}

// Create generates and stores a new refresh token for a user
//
// Possible errors:
//  - ErrTokenGeneration: if token generation fails
//  - SQL errors during insertion
// Example usage:
//  token, err := store.Create("username", time.Now().Add(24*time.Hour))

func (s *SQLRefreshTokenStore) Create(username string, expiresAt time.Time) (string, error) {
	token, err := generateToken()
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to generate refresh token for user %s: %v", username, err)
		}
		return "", err
	}

	_, err = s.db.Exec(
		`INSERT INTO refresh_tokens (token, username, expires_at) VALUES ($1, $2, $3)`,
		token, username, expiresAt,
	)
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to insert refresh token for user %s: %v", username, err)
		}
		return "", err
	}
	return token, nil
}

// Get retrieves a refresh token's associated username and expiration
//
// Possible errors:
//  - SQL errors during retrieval
// Example usage:
//  username, expiresAt, found := store.Get(token)
func (s *SQLRefreshTokenStore) Get(token string) (string, time.Time, bool) {
	var username string
	var expiresAt time.Time

	err := s.db.QueryRow(
		`SELECT username, expires_at FROM refresh_tokens WHERE token = $1`,
		token,
	).Scan(&username, &expiresAt)

	if err != nil {
		return "", time.Time{}, false
	}
	return username, expiresAt, true
}

// Delete removes a refresh token from the store
//
// Possible errors:
//  - SQL errors during deletion
// Example usage:
//  err := store.Delete(token)
func (s *SQLRefreshTokenStore) Delete(token string) error {
	_, err := s.db.Exec(`DELETE FROM refresh_tokens WHERE token = $1`, token)
	return err
}

// Cleanup removes expired refresh tokens from the store
//
// Possible errors:
//  - SQL errors during cleanup
// Example usage:
//  err := store.Cleanup()
func (s *SQLRefreshTokenStore) Cleanup() error {
	result, err := s.db.Exec(`DELETE FROM refresh_tokens WHERE expires_at < $1`, time.Now())
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to cleanup expired refresh tokens: %v", err)
		}
		return err
	}
	
	if Logger != nil {
		if rows, _ := result.RowsAffected(); rows > 0 {
			Logger.Printf("Cleaned up %d expired refresh tokens", rows)
		}
	}
	
	return nil
}

// DBSessionStore implements SessionStore with SQL database storage
// Use for multi-server deployments or when sessions need to persist across restarts
type DBSessionStore struct {
	db *sql.DB
}

// NewDBSessionStore creates a new database-backed session store with automatic cleanup
// Example usage:
//  store := NewDBSessionStore(db)
func NewDBSessionStore(db *sql.DB) *DBSessionStore {
	store := &DBSessionStore{db: db}
	go store.Cleanup()
	return store
}

// Create generates and stores a new session, returning its token
//
// Possible errors:
//  - ErrTokenGeneration: if token generation fails
//  - SQL errors during insertion
// Example usage:
//  token, err := store.Create(session)
func (d *DBSessionStore) Create(session *Session) (string, error) {
	token, err := generateToken()
	if err != nil {
		return "", err
	}

	_, err = d.db.Exec(`
		INSERT INTO sessions (token, username, is_admin, created_at, expires_at, refresh_token) 
		VALUES ($1, $2, $3, $4, $5, $6)`,
		token, session.Username, session.IsAdmin, session.CreatedAt, session.ExpiresAt, session.RefreshToken,
	)
	if err != nil {
		return "", err
	}
	return token, nil
}

// Get retrieves a session by its token
//
// Example usage:
//  session, found := store.Get(token)
func (d *DBSessionStore) Get(token string) (*Session, bool) {
	var session Session
	err := d.db.QueryRow(`
		SELECT username, is_admin, created_at, expires_at, refresh_token 
		FROM sessions 
		WHERE token = $1 AND expires_at > $2`,
		token, time.Now(),
	).Scan(&session.Username, &session.IsAdmin, &session.CreatedAt, &session.ExpiresAt, &session.RefreshToken)

	if err != nil {
		return nil, false
	}
	return &session, true
}

// Delete removes a session by its token
//
// Possible errors:
//  - SQL errors during deletion
// Example usage:
//  err := store.Delete(token)
func (d *DBSessionStore) Delete(token string) error {
	_, err := d.db.Exec(`DELETE FROM sessions WHERE token = $1`, token)
	return err
}

// Cleanup runs periodic cleanup of expired sessions
//
// Example usage:
//  store.Cleanup()
func (d *DBSessionStore) Cleanup() {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		d.db.Exec(`DELETE FROM sessions WHERE expires_at < $1`, time.Now())
	}
}

// InMemorySessionStore implements SessionStore with in-memory storage
// Thread-safe implementation suitable for single-server deployments
type InMemorySessionStore struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewInMemorySessionStore creates a new in-memory session store with automatic cleanup
// Example usage:
//  store := NewInMemorySessionStore()
func NewInMemorySessionStore() *InMemorySessionStore {
	store := &InMemorySessionStore{
		sessions: make(map[string]*Session),
	}
	go store.Cleanup()
	return store
}

// Create generates and stores a new session, returning its token
//
// Possible errors:
//  - ErrTokenGeneration: if token generation fails
// Example usage:
//  token, err := store.Create(session)
func (s *InMemorySessionStore) Create(session *Session) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	token, err := generateToken()
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to generate session token for user %s: %v", session.Username, err)
		}
		return "", err
	}

	// Ensure token uniqueness
	attempts := 0
	for {
		if _, exists := s.sessions[token]; !exists {
			break
		}
		attempts++
		if attempts > 3 {
			if Logger != nil {
				Logger.Printf("Token collision after %d attempts for user %s", attempts, session.Username)
			}
		}
		token, err = generateToken()
		if err != nil {
			if Logger != nil {
				Logger.Printf("Failed to generate session token for user %s: %v", session.Username, err)
			}
			return "", err
		}
	}

	s.sessions[token] = session
	if Logger != nil {
		tokenPreview := token
		if len(token) > 20 {
			tokenPreview = token[:20]
		}
		Logger.Printf("Session created: token=%s, user=%s, total_sessions=%d", tokenPreview, session.Username, len(s.sessions))
	}
	return token, nil
}

// Get retrieves a session by its token
//
// Example usage:
//  session, found := store.Get(token)
func (s *InMemorySessionStore) Get(token string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokenPreview := token
	if len(token) > 20 {
		tokenPreview = token[:20]
	}

	session, ok := s.sessions[token]
	if Logger != nil {
		if !ok {
			Logger.Printf("Session lookup: token=%s NOT FOUND, total_sessions=%d", tokenPreview, len(s.sessions))
		} else if session.IsExpired() {
			Logger.Printf("Session lookup: token=%s EXPIRED, user=%s", tokenPreview, session.Username)
		} else {
			Logger.Printf("Session lookup: token=%s FOUND, user=%s", tokenPreview, session.Username)
		}
	}
	if !ok || session.IsExpired() {
		return nil, false
	}
	return session, true
}

// Delete removes a session by its token
//
// Possible errors:
//  - None, error returned to satisfy interface
// Example usage:
//  err := store.Delete(token)
func (s *InMemorySessionStore) Delete(token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return nil
}

// Cleanup runs periodic cleanup of expired sessions
//
// Example usage:
//  store.Cleanup()
func (s *InMemorySessionStore) Cleanup() {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		count := 0
		for token, session := range s.sessions {
			if session.IsExpired() {
				delete(s.sessions, token)
				count++
			}
		}
		s.mu.Unlock()
		
		if Logger != nil && count > 0 {
			Logger.Printf("Cleaned up %d expired sessions", count)
		}
	}
}
