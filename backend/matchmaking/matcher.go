package matchmaking

import (
    "fmt"
	"context"
	"database/sql"
	"errors"
    "math/rand"
)

// Adds a user to the matchmaking queue
func Enqueue(ctx context.Context, db *sql.DB, userID int64, mode string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO matchmaking_queue (user_id, queued_at, mode) VALUES ($1, now(), $2)", userID, mode)
	return err
}

// Removes a user from the matchmaking queue
func Dequeue(ctx context.Context, db *sql.DB, userID int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM matchmaking_queue WHERE user_id = $1", userID)
	return err
}

type Game struct {
	ID        int64
	Player1ID int64
	Player2ID int64
    Seed      int64
    Mode      string
}
// matchmaking/matchmaking.go
var ErrNotEnoughPlayers = errors.New("not enough players")
func GetMatch(ctx context.Context, db *sql.DB) (*Game, error) {
    tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
    if err != nil { return nil, err }
    defer tx.Rollback()

    // Step 1: choose the mode whose second player arrived earliest.
    // (No FOR UPDATE here, so aggregates/windowing are fine.)
    var mode sql.NullString
    err = tx.QueryRowContext(ctx, `
        WITH per_mode AS (
            SELECT
                mode,
                (array_agg(queued_at ORDER BY queued_at))[2] AS second_queued_at
            FROM matchmaking_queue
            GROUP BY mode
        )
        SELECT mode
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
        SELECT id, user_id
        FROM matchmaking_queue
        WHERE mode = $1
        ORDER BY queued_at
        FOR UPDATE SKIP LOCKED
        LIMIT 2
    `, mode.String)
    if err != nil { return nil, fmt.Errorf("lock-two: %w", err) }
    defer rows.Close()

    var ids [2]int64
    var users [2]int64
    i := 0
    for rows.Next() && i < 2 {
        if err := rows.Scan(&ids[i], &users[i]); err != nil { return nil, fmt.Errorf("scan: %w", err) }
        i++
    }
    if err := rows.Err(); err != nil { return nil, fmt.Errorf("rows: %w", err) }

    if i < 2 {
        // Someone else likely grabbed one; just try again later.
        return nil, nil
    }

    // Delete the two matched rows
    if _, err := tx.ExecContext(ctx, `DELETE FROM matchmaking_queue WHERE id IN ($1,$2)`, ids[0], ids[1]); err != nil {
        return nil, fmt.Errorf("delete: %w", err)
    }

    seed := rand.Int63()
    g := &Game{Player1ID: users[0], Player2ID: users[1], Seed: seed, Mode: mode.String}
    if err := tx.QueryRowContext(ctx, `
        INSERT INTO matches (player1_id, player2_id, seed, mode)
        VALUES ($1,$2,$3,$4)
        RETURNING id
    `, users[0], users[1], seed, mode.String).Scan(&g.ID); err != nil {
        return nil, fmt.Errorf("insert: %w", err)
    }

    if err := tx.Commit(); err != nil { return nil, fmt.Errorf("commit: %w", err) }
    return g, nil
}
