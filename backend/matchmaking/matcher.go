package matchmaking

import (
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

    rows, err := tx.QueryContext(ctx, `
        WITH candidates AS (
            SELECT id, user_id, mode, queued_at,
                   ROW_NUMBER() OVER (PARTITION BY mode ORDER BY queued_at) AS rn
            FROM matchmaking_queue
            FOR UPDATE SKIP LOCKED
        ),
        chosen_mode AS (
            -- rn = 2 exists only for modes with >= 2 players.
            -- Order by the time of the second player to pick the earliest completable match.
            SELECT mode
            FROM candidates
            WHERE rn = 2
            ORDER BY queued_at
            LIMIT 1
        )
        SELECT id, user_id, mode
        FROM candidates
        WHERE mode = (SELECT mode FROM chosen_mode)
          AND rn IN (1, 2)
        ORDER BY rn;
    `)

    if err != nil { return nil, err }
    defer rows.Close()

    var ids [2]int64
    var users [2]int64
    var mode string
    i := 0

    for rows.Next() && i < 2 {
        var id, user int64
        var m string
        if err := rows.Scan(&id, &user, &m); err != nil {
            return nil, err
        }
        ids[i] = id
        users[i] = user
        if i == 0 {
            mode = m
        }
        i++
    }
    if err := rows.Err(); err != nil {
        return nil, err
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
    g := &Game{Player1ID: users[0], Player2ID: users[1], Seed: seed, Mode: mode}
    if err := tx.QueryRowContext(ctx,
        `INSERT INTO matches (player1_id, player2_id, seed, mode) VALUES ($1,$2,$3,$4) RETURNING id`,
        users[0], users[1], seed, mode).Scan(&g.ID); err != nil {
        return nil, err
    }

    if err := tx.Commit(); err != nil { return nil, err }
    return g, nil
}
