// handlers/match_ws.go
package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"nhooyr.io/websocket"

	mm "backend-API/matchmaking"
)

type wsIn struct {
	Type     string `json:"type"`
	PlayerID int64  `json:"player_id,omitempty"` 
}

type wsOut struct {
	Type       string `json:"type"`
	Info       string `json:"info,omitempty"`
	GameID     int64  `json:"game_id,omitempty"`
	Player1ID  int64  `json:"player1_id,omitempty"`
	Player2ID  int64  `json:"player2_id,omitempty"`
    Seed       int64  `json:"seed,omitempty"`
	ServerIP   string `json:"server_ip,omitempty"`
	ServerPort int    `json:"server_port,omitempty"`
}

// in-process waiting room (player_id -> connection) ---

type client struct {
	ws *websocket.Conn
	mu sync.Mutex 
}

var waiting = struct {
	sync.Mutex
	m map[int64]*client
}{m: make(map[int64]*client)}

func registerWaiting(id int64, c *client) {
	waiting.Lock()
	waiting.m[id] = c
	waiting.Unlock()
	log.Printf("matchmaking: registered player %d", id)
}

func unregisterWaiting(id int64, c *client) {
	waiting.Lock()
	if waiting.m[id] == c {
		delete(waiting.m, id)
	}
	waiting.Unlock()
	log.Printf("matchmaking: unregistered player %d", id)
}

// pushJSON writes with its own short-lived background context to avoid cancellation races.
func pushJSON(c *client, v any) error {
	data, _ := json.Marshal(v)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ws.Write(ctx, websocket.MessageText, data)
}

// notifyBoth looks up both players and pushes `match_found`.
// Important: we do NOT close the sockets here; we let clients close after handling.
func notifyBoth(g *mm.Game, ip string, port int) {
	waiting.Lock()
	c1 := waiting.m[g.Player1ID]
	c2 := waiting.m[g.Player2ID]
	waiting.Unlock()

	msg := wsOut{
		Type:       "match_found",
		GameID:     g.ID,
		Player1ID:  g.Player1ID,
		Player2ID:  g.Player2ID,
		ServerIP:   ip,
		ServerPort: port,
	}

	log.Printf("matchmaking: notifying players p1=%d p2=%d game=%d", g.Player1ID, g.Player2ID, g.ID)

	if c1 != nil {
		_ = pushJSON(c1, msg)
	}
	if c2 != nil && c2 != c1 {
		_ = pushJSON(c2, msg)
	}
}

// MatchWS handles: accept → expect {"type":"queue_me","player_id":...} → enqueue → try match → either:
// - push `match_found` to both (if matched now), or
// - send `queued` and keep the socket open (another request will match later and notify this one)
func MatchWS(db *sql.DB) http.HandlerFunc {
	gameIP := getenv("GAME_SERVER_IP", "127.0.0.1")
	gamePort := atoi(getenv("GAME_SERVER_PORT", "3456"))

	return func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"}, // tighten in prod
		})
		if err != nil {
			return
		}

		ctx := r.Context()
		c := &client{ws: ws}

		// Expect first message
		_, data, err := ws.Read(ctx)
		if err != nil {
			_ = ws.Close(websocket.StatusAbnormalClosure, "read failed")
			return
		}
		var in wsIn
		_ = json.Unmarshal(data, &in)
		if in.Type != "queue_me" || in.PlayerID == 0 {
			_ = pushJSON(c, wsOut{Type: "error", Info: `send {"type":"queue_me","player_id":<id>}`})
			_ = ws.Close(websocket.StatusPolicyViolation, "bad_request")
			return
		}

		// Register this connection as "waiting" (so another request can notify it)
		registerWaiting(in.PlayerID, c)
		defer unregisterWaiting(in.PlayerID, c)

		// Enqueue in DB
		if err := mm.Enqueue(ctx, db, in.PlayerID); err != nil {
			_ = pushJSON(c, wsOut{Type: "error", Info: "enqueue_failed"})
			_ = ws.Close(websocket.StatusInternalError, "enqueue_failed")
			return
		}

		// Try immediate match
		game, err := mm.GetMatch(ctx, db)
		if err != nil {
			_ = pushJSON(c, wsOut{Type: "error", Info: "match_failed"})
			_ = ws.Close(websocket.StatusInternalError, "match_failed")
			return
		}

		if game != nil {
			// We formed a match right now → notify both players.
			notifyBoth(game, gameIP, gamePort)
			// Return; defer will close this socket unless the client already closed after receiving.
			return
		}

		// Not enough players yet → ACK and keep open. Another request will later call notifyBoth.
		_ = pushJSON(c, wsOut{Type: "queued"})

		// Keep-alive/read loop. If client disconnects, we exit, defer unregister + close will run.
		for {
			if _, _, err := ws.Read(ctx); err != nil {
				_ = ws.Close(websocket.StatusNormalClosure, "client_left")
				return
			}
		}
	}
}

// helpers
func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
