package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	util "backend-API/Utils"

	_ "github.com/lib/pq"
)

// Config represents the minimal PostgreSQL connection configuration loaded
// from a JSON file
// SSL mode defaults to "disable" if not set
type Config struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode"`

	// Pool configuration, defaults to pg defaults if not set
	MaxOpenConns    int    `json:"max_open_conns,omitempty"`
	MaxIdleConns    int    `json:"max_idle_conns,omitempty"`
	ConnMaxLifetime string `json:"conn_max_lifetime,omitempty"`
	ConnMaxIdleTime string `json:"conn_max_idle_time,omitempty"`
}

// LoadConfigFromFile reads, parses, and validates the JSON configuration from
// the provided filesystem path. It returns a populated Config value with
// default values applied where appropriate.
//
// Possible errors:
//   - failure to open or read the file
//   - invalid JSON syntax
//   - missing required fields (host, port, user, password, dbname)
func LoadConfigFromFile(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse json config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	// disable SSL by default TODO: change to "require" in production
	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}

	return cfg, nil
}

// validate ensures the required configuration fields are set
// It returns an if any required field is missing
// Possible errors:
//   - incomplete database configuration values
func (c Config) validate() error {
	if c.Host == "" || c.Port == "" || c.User == "" || c.Password == "" || c.DBName == "" {
		return errors.New("incomplete database configuration values")
	}

	return nil
}

// dsn constructs the PostgreSQL DSN string from the Config fields
func (c Config) dsn() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

// Open establishes a new database connection using the provided Config
// It returns a connected *sql.DB or an error if the connection or ping fails
// Possible errors:
//   - failed to connect to database
//   - failed to ping database
func Open(cfg Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.dsn())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Printf("Connected to Postgres %s:%s", cfg.Host, cfg.Port)

	return db, nil
}

// OpenWithRetry repeatedly tries to create a connection to the database
// Returning the first successful *sql.DB, or an error no connection is established
// Possible errors:
//   - all attempts to connect failed
func OpenWithRetry(cfg Config, attempts int, delay time.Duration) (*sql.DB, error) {
	for i := 1; i <= attempts; i++ {
		db, err := Open(cfg)
		if err == nil {
			return db, nil
		}
		log.Printf("db attempt %d/%d failed: %v", i, attempts, err)
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("all attempts failed")
}

// MustOpen calls OpenWithRetry and panics if a connection cannot be established
func MustOpen(cfg Config) *sql.DB {
	db, err := OpenWithRetry(cfg, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	return db
}

// ApplyPool applies the provided pool settings to the given *sql.DB instance
// Missing or zero values leave the corresponding setting at its default
func ApplyPool(db *sql.DB, cfg Config) {
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if d, ok := parseDuration(cfg.ConnMaxLifetime); ok && d > 0 {
		db.SetConnMaxLifetime(d)
	}
	if d, ok := parseDuration(cfg.ConnMaxIdleTime); ok && d > 0 {
		db.SetConnMaxIdleTime(d)
	}
}

// parseDuration attempts to parse a Go duration string
// returns the duration and a boolean indicating success
func parseDuration(s string) (time.Duration, bool) {
	if s == "" {
		return 0, false
	}

	d, err := time.ParseDuration(s)
	if err != nil {
		util.LogError(err, "parseDuration: invalid duration")
		return 0, false
	}

	return d, true
}
