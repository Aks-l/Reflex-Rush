package models

import (
	"database/sql"
	"time"
)

// Struct representing a user record in the database
type User struct {
	ID          int64     `json:"id"`
	Email       *string   `json:"email,omitempty" validate:"omitempty,email"`
	Username    *string   `json:"username,omitempty" validate:"omitempty,min=0,max=12,alphanum"`
	DisplayName *string   `json:"display_name,omitempty" validate:"omitempty,min=0,max=12,alphanum"`
	CountryCode *string   `json:"country_code,omitempty" validate:"omitempty,iso3166_1_alpha2"`
	CreatedAt   time.Time `json:"created_at"`
}

// UserRow mirrors the users table using sql.Null* for nullable columns and can
// be used with Scan to avoid repetitive var blocks in handlers.
type UserRow struct {
	ID          int64
	Email       sql.NullString
	Username    sql.NullString
	DisplayName sql.NullString
	CountryCode sql.NullString
	CreatedAt   time.Time
}

// ToModel converts a UserRow into the public User model with pointer fields.
func (r UserRow) ToModel() User {
	var u User
	u.ID = r.ID
	if r.Email.Valid {
		s := r.Email.String
		u.Email = &s
	}
	if r.Username.Valid {
		s := r.Username.String
		u.Username = &s
	}
	if r.DisplayName.Valid {
		s := r.DisplayName.String
		u.DisplayName = &s
	}
	if r.CountryCode.Valid {
		s := r.CountryCode.String
		u.CountryCode = &s
	}
	u.CreatedAt = r.CreatedAt
	return u
}

// NewUser is the payload for registering a new user
type NewUserStruct struct {
	Email       string  `json:"email" validate:"required,email"`
	Username    string  `json:"username" validate:"required,min=0,max=12,alphanum"`
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,min=0,max=12,alphanum"`
	CountryCode *string `json:"country_code,omitempty" validate:"required,iso3166_1_alpha2"`
	Password    string  `json:"password" validate:"required,min=8,max=40"` //Should be hashed before storage
}

// UserData supports partial updates; nil fields are not modified
type UserDataStruct struct {
	Email       *string `json:"email,omitempty" validate:"omitempty,email"`
	Username    *string `json:"username,omitempty" validate:"omgit staitempty,min=0,max=12,alphanum"`
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,min=0,max=12,alphanum"`
	CountryCode *string `json:"country_code,omitempty" validate:"omitempty,iso3166_1_alpha2"`
}

type LeaderboardEntry struct {
	Score       *float64 `json:"score"`
	Displayname *string  `json:"display_name" validate:"omitempty,min=0,max=12,alphanum"`
	Mode        *string  `json:"mode"`
	CountryCode *string  `json:"country_code" `
}

type Stats struct {
	GamesPlayed       int64   `json:"Total Games played"`
	TopScore          float64 `json:"Top score"`
	AverageScore      float64 `json:"Average score"`
	MultiplayerScore  float64 `json:"Top multiplayer score"`
	SingleplayerScore float64 `json:"Top singleplayer score"`
	CustomScore       float64 `json:"Top custom score"`
	TotalWins         int64   `json:"Total Monthly wins"`
	TotalLosses       int64   `json:"Total Monthly losses"`
}

type Match struct {
	DisplayName1 string `json:"display_name"`
	DisplayName2 string `json:"opponent_display_name"`
	GameMode     string `json:"game_mode"`
	Result       string `json:"result"` // "win", "loss", "draw"
	Date         string `json:"date"`   // ISO 8601 format
}

type Profile struct {
	Stats   Stats   `json:"stats"`
	Matches []Match `json:"matches"`
}

type LeaderboardParams struct {
	Mode     string
	Period   string
	Cursor   sql.NullInt64
	Username string
	Limit    int
}
