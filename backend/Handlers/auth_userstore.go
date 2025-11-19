package handlers

import (
	"database/sql"
	"errors"

	"authmodule/pkg/authmodule"

	"golang.org/x/crypto/bcrypt"
)

// UserStore implements the authmodule.UserStore interface
// It handles user authentication and user info retrieval
type UserStore struct {
	DB *sql.DB
}

// Authenticate verifies username/password and returns user info
//
// Parameters:
// - username: the username of the user trying to authenticate
// - password: the plaintext password provided by the user
//
// Possible errors:
//   - "user not found": if the username does not exist
//   - "invalid password": if the password is incorrect
//   - SQL errors during querying
//
// Example usage:
//
//	user, isAdmin, err := userStore.Authenticate("username", "password")
func (u *UserStore) Authenticate(username, password string) (*authmodule.User, bool, error) {
	var hashedPassword string
	var isAdmin bool

	err := u.DB.QueryRow(`
		SELECT ld.password_hash, u.is_admin
		FROM login_details ld
		JOIN users u ON ld.username = u.username
		WHERE ld.username = $1
	`, username).Scan(&hashedPassword, &isAdmin)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false, errors.New("user not found")
		}
		return nil, false, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return nil, false, errors.New("invalid password")
	}

	return &authmodule.User{
		Username: username,
		IsAdmin:  isAdmin,
	}, isAdmin, nil
}

// GetUserInfo returns users admin status
//
// Parameters:
// - username: the username of the user whose info is being retrieved
//
// Possible errors:
//   - "user not found": if the username does not exist
//   - SQL errors during querying
//
// Example usage:
//
//	isAdmin, err := userStore.GetUserInfo("username")
func (u *UserStore) GetUserInfo(username string) (bool, error) {
	var isAdmin bool
	err := u.DB.QueryRow(`
		SELECT is_admin FROM users WHERE username = $1
	`, username).Scan(&isAdmin)

	if err != nil {
		if err == sql.ErrNoRows {
			return false, errors.New("user not found")
		}
		return false, err
	}

	return isAdmin, nil
}
