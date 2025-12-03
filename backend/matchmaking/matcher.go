package matchmaking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
)

// Adds a user to the matchmaking queue
func Enqueue(ctx context.Context, db *sql.DB, username string, mode string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO matchmaking_queue (username, queued_at, game_mode) VALUES ($1, now(), $2)", username, mode)
	return err
}

// Removes a user from the matchmaking queue
func Dequeue(ctx context.Context, db *sql.DB, username string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM matchmaking_queue WHERE username = $1", username)
	return err
}

type Game struct {
	ID              int64
	Player1Username string
	Player2Username string
	Seed            int64
	Mode            string
}

// matchmaking/matchmaking.go
var ErrNotEnoughPlayers = errors.New("not enough players")

func GetMatch(ctx context.Context, db *sql.DB) (*Game, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Step 1: choose the mode whose second player arrived earliest.
	// (No FOR UPDATE here, so aggregates/windowing are fine.)
	var mode sql.NullString
	err = tx.QueryRowContext(ctx, `
        WITH per_mode AS (
            SELECT
                game_mode,
                (array_agg(queued_at ORDER BY queued_at))[2] AS second_queued_at
            FROM matchmaking_queue
            GROUP BY game_mode
        )
        SELECT game_mode
        FROM per_mode
        WHERE second_queued_at IS NOT NULL
        ORDER BY second_queued_at
        LIMIT 1
    `).Scan(&mode)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("choose-mode: %w", err)
	}
	if !mode.Valid {
		// No mode has at least two players right now.
		return nil, nil
	}

	// Step 2: lock and fetch two players for that mode.
	rows, err := tx.QueryContext(ctx, `
        SELECT id, username
        FROM matchmaking_queue
        WHERE game_mode = $1
        ORDER BY queued_at
        FOR UPDATE SKIP LOCKED
        LIMIT 2
    `, mode.String)
	if err != nil {
		return nil, fmt.Errorf("lock-two: %w", err)
	}
	defer rows.Close()

	var ids [2]int64
	var usernames [2]string
	i := 0
	for rows.Next() && i < 2 {
		if err := rows.Scan(&ids[i], &usernames[i]); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		i++
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}

	if i < 2 {
		// Someone else likely grabbed one; just try again later.
		return nil, nil
	}

	// Delete the two matched rows
	if _, err := tx.ExecContext(ctx, `DELETE FROM matchmaking_queue WHERE id IN ($1,$2)`, ids[0], ids[1]); err != nil {
		return nil, fmt.Errorf("delete: %w", err)
	}

	seed := rand.Int63()
	g := &Game{
		Player1Username: usernames[0],
		Player2Username: usernames[1],
		Seed:            seed,
		Mode:            mode.String,
	}
	if err := tx.QueryRowContext(ctx, `
        INSERT INTO matches (player1_username, player2_username, seed, game_mode)
        VALUES ($1,$2,$3,$4)
        RETURNING id
    `, usernames[0], usernames[1], seed, mode.String).Scan(&g.ID); err != nil {
		return nil, fmt.Errorf("insert: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return g, nil
}
