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

type Game struct {
	ID        int64
	Player1ID int64
	Player2ID int64
}

// Attempts to find a match for two players in the matchmaking queue.
// Then adds them to a new game and removes them from the queue.
func GetMatch(ctx context.Context, db *sql.DB) (*Game, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var player1ID, player2ID int64
	err = tx.QueryRowContext(ctx, "SELECT user_id FROM matchmaking_queue ORDER BY created_at LIMIT 2 FOR UPDATE").Scan(&player1ID, &player2ID)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM matchmaking_queue WHERE user_id IN (?, ?)", player1ID, player2ID)
	if err != nil {
		return nil, err
	}
	game := &Game{
		Player1ID: player1ID,
		Player2ID: player2ID,
	}
	err = tx.QueryRowContext(ctx, "INSERT INTO games (player1_id, player2_id) VALUES (?, ?) RETURNING id", player1ID, player2ID).Scan(&game.ID)
	if err != nil {
		return nil, err
	}
	return game, tx.Commit()
}