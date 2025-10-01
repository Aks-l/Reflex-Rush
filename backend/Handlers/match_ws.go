package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"nhooyr.io/websocket"

	mm "backend-API/matchmaking"
)

type wsIn struct {
	Type     string `json:"type"`
	PlayerID int64  `json:"player_id,omitempty"` // for dev; derive from JWT in prod
}

type wsOut struct {
	Type       string `json:"type"`
	Info       string `json:"info,omitempty"`
	GameID     int64  `json:"game_id,omitempty"`
	Player1ID  int64  `json:"player1_id,omitempty"`
	Player2ID  int64  `json:"player2_id,omitempty"`
	ServerIP   string `json:"server_ip,omitempty"`
	ServerPort int    `json:"server_port,omitempty"`
}

func MatchWS(db *sql.DB) http.HandlerFunc {
    gameIP := getenv("GAME_SERVER_IP", "127.0.0.1")
    gamePort := atoi(getenv("GAME_SERVER_PORT", "3456"))

    return func(w http.ResponseWriter, r *http.Request) {
        ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
            OriginPatterns: []string{"*"}, // tighten in prod
        })
        if err != nil { return }

        ctx := r.Context()

        // Read first JSON message
        _, data, err := ws.Read(ctx)
        if err != nil {
            _ = ws.Close(websocket.StatusAbnormalClosure, "read failed")
            return
        }

        var in wsIn
        _ = json.Unmarshal(data, &in)
        if in.Type != "queue_me" || in.PlayerID == 0 {
            _ = writeJSON(ctx, ws, wsOut{Type: "error", Info: `send {"type":"queue_me","player_id":<id>}`})
            _ = ws.Close(websocket.StatusPolicyViolation, "bad_request")
            return
        }

        if err := mm.Enqueue(ctx, db, in.PlayerID); err != nil {
            // log.Printf("enqueue: %v", err)
            _ = writeJSON(ctx, ws, wsOut{Type: "error", Info: "enqueue_failed"})
            _ = ws.Close(websocket.StatusInternalError, "enqueue_failed")
            return
        }

        // Try immediate match
        game, err := mm.GetMatch(ctx, db)
        if err != nil {
            // log.Printf("getmatch: %v", err)
            _ = writeJSON(ctx, ws, wsOut{Type: "error", Info: "match_failed"})
            _ = ws.Close(websocket.StatusInternalError, "match_failed")
            return
        }

        if game == nil {
            // Not enough players yet — ACK and keep the socket open
            _ = writeJSON(ctx, ws, wsOut{Type: "queued"})

            // Simple keep-alive / wait loop
            for {
                if _, _, err := ws.Read(ctx); err != nil {
                    // Optionally dequeue on disconnect:
                    // _, _ = db.ExecContext(context.Background(),
                    //     `DELETE FROM public.matchmaking_queue WHERE user_id = $1`, in.PlayerID)
                    _ = ws.Close(websocket.StatusNormalClosure, "client_left")
                    return
                }
                // (Optional) handle pings or client messages here
            }
        }

        // Matched right now — tell client and close with a meaningful reason
        _ = writeJSON(ctx, ws, wsOut{
            Type:       "match_found",
            GameID:     game.ID,
            Player1ID:  game.Player1ID,
            Player2ID:  game.Player2ID,
            ServerIP:   gameIP,
            ServerPort: gamePort,
        })
        _ = ws.Close(websocket.StatusNormalClosure, "matched")
    }
}

// helpers
func writeJSON(ctx context.Context, ws *websocket.Conn, v any) error {
	data, _ := json.Marshal(v)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return ws.Write(ctx, websocket.MessageText, data)
}

func getenv(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
func atoi(s string) int           { n, _ := strconv.Atoi(s); return n }
