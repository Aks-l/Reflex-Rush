package matchmaking

import (
	"context"
	"database/sql"
)

// Adds a user to the matchmaking queue.
func Enqueue(ctx context.Context, db *sql.DB, userID int64) error {
	_, err := db.ExecContext(ctx, "INSERT INTO matchmaking_queue (user_id) VALUES (?)", userID)
	return err
}

// Removes a user from the matchmaking queue.
func Dequeue(ctx context.Context, db *sql.DB, userID int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM matchmaking_queue WHERE user_id = ?", userID)
	return err
}
