package matchmaking

import (
	"context"
	"database/sql"
)

func EndGame(ctx context.Context, db *sql.DB, username string) error {
	_, err := db.ExecContext(ctx, "UPDATE matches SET winner_username = $1 WHERE winner_username IS NULL AND (player1_username = $1 OR player2_username = $1);", username)
	return err
}
