package matchmaking

import (
	"context"
	"database/sql"
	"errors"
    "math/rand"
)

// Adds a user to the matchmaking queue
func Enqueue(ctx context.Context, db *sql.DB, userID int64) error {
	_, err := db.ExecContext(ctx, "INSERT INTO matchmaking_queue (user_id, queued_at) VALUES ($1, now())", userID)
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
}
// matchmaking/matchmaking.go
var ErrNotEnoughPlayers = errors.New("not enough players")

func GetMatch(ctx context.Context, db *sql.DB) (*Game, error) {
    tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
    if err != nil { return nil, err }
    defer tx.Rollback()

    rows, err := tx.QueryContext(ctx, `
        SELECT id, user_id
        FROM matchmaking_queue
        ORDER BY queued_at
        FOR UPDATE SKIP LOCKED
        LIMIT 2`)
    if err != nil { return nil, err }
    defer rows.Close()

    var ids [2]int64
    var users [2]int64
    i := 0
    for rows.Next() && i < 2 {
        if err := rows.Scan(&ids[i], &users[i]); err != nil { return nil, err }
        i++
    }
    if i < 2 {
        // Not an error; just not enough players
        return nil, nil
    }

    if _, err := tx.ExecContext(ctx,
        `DELETE FROM matchmaking_queue WHERE id IN ($1,$2)`, ids[0], ids[1]); err != nil {
        return nil, err
    }
    var seed int64 = rand.Int63()
    g := &Game{Player1ID: users[0], Player2ID: users[1], Seed: seed}
    if err := tx.QueryRowContext(ctx,
        `INSERT INTO matches (player1_id, player2_id, seed) VALUES ($1,$2,$3) RETURNING id`,
        users[0], users[1], seed).Scan(&g.ID); err != nil {
        return nil, err
    }

    if err := tx.Commit(); err != nil { return nil, err }
    return g, nil
}
