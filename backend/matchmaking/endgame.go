package matchmaking

import (
	"context"
	"database/sql"
)

func EndGame(ctx context.Context, db *sql.DB, playerid int64) error {
	_, err := db.ExecContext(ctx, "UPDATE matches SET winner_id = $1 WHERE winner_id IS NULL AND (player1_id = $1 OR player2_id = $1);", playerid)
	return err
}
