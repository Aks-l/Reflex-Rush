package authmodule

import (
	"encoding/json"
	"io"
	"log"
	"time"
)

var Logger *log.Logger

// AuthModule coordinates session management, refresh tokens, and user authentication
type AuthModule struct {
	Sessions      SessionStore
	RefreshTokens RefreshTokenStore
	Users         UserStore
}

// Login authenticates a user and returns session and refresh tokens
//
// Possible errors:
//   - ErrInvalidBody: if the request body is malformed
//   - ErrInvalidCredentials: if the username or password is incorrect
//
// Example usage:
//
//	resp, err := authModule.Login(requestBody)
func (a *AuthModule) Login(body io.Reader) (*LoginResponse, error) {
	var req LoginRequest

	if err := json.NewDecoder(body).Decode(&req); err != nil {
		if Logger != nil {
			Logger.Printf("Login failed: invalid request body")
		}
		return nil, ErrInvalidBody
	}

	user, isAdmin, err := a.Users.Authenticate(req.Username, req.Password)
	if err != nil {
		if Logger != nil {
			Logger.Printf("Login failed for user %s: %v", req.Username, err)
		}
		return nil, err
	}
	if user == nil {
		if Logger != nil {
			Logger.Printf("Login failed for user %s: invalid credentials", req.Username)
		}
		return nil, ErrInvalidCredentials
	}

	now := time.Now()
	refreshToken, err := a.RefreshTokens.Create(user.Username, now.Add(RefreshTokenDuration))
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to create refresh token for user %s: %v", user.Username, err)
		}
		return nil, err
	}

	session := &Session{
		Username:     user.Username,
		IsAdmin:      isAdmin,
		CreatedAt:    now,
		ExpiresAt:    now.Add(SessionDuration),
		RefreshToken: refreshToken,
	}

	sessionToken, err := a.Sessions.Create(session)
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to create session for user %s: %v", user.Username, err)
		}
		return nil, err
	}

	if Logger != nil {
		Logger.Printf("User %s logged in successfully (admin: %v)", user.Username, isAdmin)
	}

	return &LoginResponse{
		SessionToken:     sessionToken,
		RefreshToken:     refreshToken,
		SessionExpiresAt: session.ExpiresAt.Unix(),
		RefreshExpiresAt: now.Add(RefreshTokenDuration).Unix(),
		Username:         user.Username,
		IsAdmin:          isAdmin,
	}, nil
}

// Refresh exchanges a valid refresh token for a new session token
//
// Possible errors:
//   - ErrInvalidBody: if the request body is malformed
//   - ErrInvalidRefresh: if the refresh token is invalid
//
// Example usage:
//
//	resp, err := authModule.Refresh(requestBody)
func (a *AuthModule) Refresh(body io.Reader) (*RefreshResponse, error) {
	var req RefreshRequest

	if err := json.NewDecoder(body).Decode(&req); err != nil {
		if Logger != nil {
			Logger.Printf("Refresh failed: invalid request body")
		}
		return nil, ErrInvalidBody
	}

	username, expiresAt, found := a.RefreshTokens.Get(req.RefreshToken)
	if !found {
		if Logger != nil {
			Logger.Printf("Refresh failed: invalid refresh token")
		}
		return nil, ErrInvalidRefresh
	}

	if time.Now().After(expiresAt) {
		if Logger != nil {
			Logger.Printf("Refresh failed for user %s: token expired", username)
		}
		return nil, ErrRefreshExpired
	}

	isAdmin, err := a.Users.GetUserInfo(username)
	if err != nil {
		if Logger != nil {
			Logger.Printf("Refresh failed for user %s: %v", username, err)
		}
		return nil, err
	}

	// Delete old refresh token
	if err := a.RefreshTokens.Delete(req.RefreshToken); err != nil {
		if Logger != nil {
			Logger.Printf("Failed to delete old refresh token for user %s: %v", username, err)
		}
		return nil, err
	}

	// Create new refresh token
	now := time.Now()
	newRefreshToken, err := a.RefreshTokens.Create(username, now.Add(RefreshTokenDuration))
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to create new refresh token for user %s: %v", username, err)
		}
		return nil, err
	}

	session := &Session{
		Username:     username,
		IsAdmin:      isAdmin,
		CreatedAt:    now,
		ExpiresAt:    now.Add(SessionDuration),
		RefreshToken: newRefreshToken,
	}

	sessionToken, err := a.Sessions.Create(session)
	if err != nil {
		if Logger != nil {
			Logger.Printf("Failed to create session for user %s: %v", username, err)
		}
		return nil, err
	}

	if Logger != nil {
		Logger.Printf("Session refreshed for user %s with new refresh token", username)
	}

	return &RefreshResponse{
		SessionToken:     sessionToken,
		RefreshToken:     newRefreshToken,
		SessionExpiresAt: session.ExpiresAt.Unix(),
		RefreshExpiresAt: now.Add(RefreshTokenDuration).Unix(),
	}, nil
}

// Logout invalidates both session and refresh tokens
//
// Possible errors:
//   - ErrNoToken: if no session token is provided
//   - ErrInvalidBody: if the request body is malformed
//
// Example usage:
//
//	err := authModule.Logout(sessionToken, requestBody)
func (a *AuthModule) Logout(sessionToken string, body io.Reader) error {
	if sessionToken == "" {
		if Logger != nil {
			Logger.Printf("Logout failed: no session token provided")
		}
		return ErrNoToken
	}

	var req LogoutRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		if Logger != nil {
			Logger.Printf("Logout failed: invalid request body")
		}
		return ErrInvalidBody
	}

	// Get session to log username before deletion
	var username string
	if session, found := a.Sessions.Get(sessionToken); found {
		username = session.Username
	}

	// Delete session token
	if err := a.Sessions.Delete(sessionToken); err != nil {
		if Logger != nil {
			Logger.Printf("Failed to delete session token: %v", err)
		}
		return err
	}

	// Delete refresh token
	if err := a.RefreshTokens.Delete(req.RefreshToken); err != nil {
		if Logger != nil {
			Logger.Printf("Failed to delete refresh token: %v", err)
		}
		return err
	}

	if Logger != nil && username != "" {
		Logger.Printf("User %s logged out successfully", username)
	}

	return nil
}

// ValidateSession checks if a session token is valid and returns the session
//
// Possible errors:
//   - ErrNoToken: if no session token is provided
//
// Example usage:
//
//	session, err := authModule.ValidateSession(sessionToken)
func (a *AuthModule) ValidateSession(token string) (*Session, error) {
	if token == "" {
		return nil, ErrNoToken
	}

	session, found := a.Sessions.Get(token)
	if !found {
		if Logger != nil {
			Logger.Printf("Validation failed: session not found")
		}
		return nil, ErrSessionExpired
	}

	if session.IsExpired() {
		if Logger != nil {
			Logger.Printf("Validation failed for user %s: session expired", session.Username)
		}
		return nil, ErrSessionExpired
	}

	return session, nil
}
