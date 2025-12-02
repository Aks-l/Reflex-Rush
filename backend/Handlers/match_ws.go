package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"authmodule/pkg/authmodule"

	"nhooyr.io/websocket"

	mm "backend-API/matchmaking"
)

// --------- wire protocol ---------

type wsIn struct {
	// General fields
	Type     string `json:"type"`
	PlayerID int64  `json:"player_id,omitempty"`
	Mode     string `json:"game_mode,omitempty"`

	// General multiplayer fields
	NewScore float32 `json:"new_score,omitempty"`

	// Versus mode fields
	Timestamp float64 `json:"timestamp,omitempty"`
	CoordX    float64 `json:"coordx,omitempty"`
	CoordY    float64 `json:"coordy,omitempty"`
	EmoteID   int64   `json:"emote_id,omitempty"`
}

type wsOut struct {
	Type string `json:"type"`
	Info string `json:"info,omitempty"`

	Mode string `json:"game_mode,omitempty"`

	// match_found
	GameID          int64  `json:"game_id,omitempty"`
	Player1Username string `json:"player1_username,omitempty"`
	Player2Username string `json:"player2_username,omitempty"`
	Seed            int64  `json:"seed,omitempty"`

	// score_update fanout
	FromUsername string  `json:"from_username,omitempty"`
	Score        float32 `json:"score,omitempty"`

	// Versus mode fields
	Timestamp float64 `json:"timestamp,omitempty"`
	CoordX    float64 `json:"coordx,omitempty"`
	CoordY    float64 `json:"coordy,omitempty"`
	// emotes
	EmoteID int64 `json:"emote_id,omitempty"`
}

// --------- connection + registries ---------

type client struct {
	ws *websocket.Conn
	mu sync.Mutex // serialize writes
}

func (c *client) sendJSON(v any) error {
	data, _ := json.Marshal(v)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ws.Write(ctx, websocket.MessageText, data)
}

// players waiting to be matched (username -> conn)
var waiting = struct {
	sync.Mutex
	m map[string]*client
}{m: make(map[string]*client)}

// active in-game connections (username -> conn)
var ingame = struct {
	sync.Mutex
	m map[string]*client
}{m: make(map[string]*client)}

// opponent lookup once in game (username -> opponent_username)
var opponent = struct {
	sync.Mutex
	m map[string]string
}{m: make(map[string]string)}

func registerWaiting(username string, c *client) {
	waiting.Lock()
	// replace any old socket for same player
	if prev := waiting.m[username]; prev != nil && prev != c {
		_ = prev.ws.Close(websocket.StatusNormalClosure, "replaced")
	}
	waiting.m[username] = c
	waiting.Unlock()
	log.Printf("wait: +%s", username)
}

func unregisterWaiting(username string, c *client) {
	waiting.Lock()
	if waiting.m[username] == c {
		delete(waiting.m, username)
	}
	waiting.Unlock()
	log.Printf("wait: -%s", username)
}

func registerInGame(p1, p2 string, c1, c2 *client) {
	ingame.Lock()
	if c1 != nil {
		ingame.m[p1] = c1
	}
	if c2 != nil {
		ingame.m[p2] = c2
	}
	ingame.Unlock()

	opponent.Lock()
	opponent.m[p1] = p2
	opponent.m[p2] = p1
	opponent.Unlock()
}

func unregisterInGame(username string, c *client) {
	ingame.Lock()
	if ingame.m[username] == c {
		delete(ingame.m, username)
	}
	ingame.Unlock()

	opponent.Lock()
	delete(opponent.m, username)
	opponent.Unlock()
}

// removePlayerFromGame forcefully removes a player and its opponent mapping
func removePlayerFromGame(username string) {
	if username == "" {
		return
	}
	ingame.Lock()
	delete(ingame.m, username)
	ingame.Unlock()

	opponent.Lock()
	other, ok := opponent.m[username]
	delete(opponent.m, username)
	if ok && other != "" {
		delete(opponent.m, other)
	}
	opponent.Unlock()
}

// --------- dispatcher endpoint ---------

// WSMux upgrades to WS, then routes per-message by "type".
// Supported types:
//   - "queue_me": enqueue player and try to match; pushes "queued" or "match_found"
//   - "update_score": relays to the opponent if in a match (and can update DB if you want)
func WSMux(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Authenticate user from context (set by AuthMiddleware)
		thisUsername, _, ok := authmodule.GetUserFromContext(r)
		if !ok {
			log.Printf("WebSocket: authentication required")
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"}, // tighten in prod
		})
		if err != nil {
			return
		}
		defer ws.Close(websocket.StatusNormalClosure, "")

		ctx := r.Context()
		c := &client{ws: ws}

		// Track this connection's player for cleanup
		var isWaiting bool
		var isInGame bool

		defer func() {
			if isWaiting {
				unregisterWaiting(thisUsername, c)
				// also remove from DB queue
				_ = mm.Dequeue(context.Background(), db, thisUsername)
			}
			if isInGame {
				unregisterInGame(thisUsername, c)
			}
		}()

		for {
			_, data, err := ws.Read(ctx)
			if err != nil {
				// client left
				return
			}
			var in wsIn
			if json.Unmarshal(data, &in) != nil {
				_ = c.sendJSON(wsOut{Type: "error", Info: "bad_json"})
				continue
			}

			switch in.Type {

			case "queue_me":
				// require existing game mode
				if in.Mode != "versus" && in.Mode != "casual" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "invalid_mode"})
					continue
				}

				// register as waiting and enqueue in DB using authenticated username
				registerWaiting(thisUsername, c)
				isWaiting = true
				if err := mm.Enqueue(ctx, db, thisUsername, in.Mode); err != nil {
					_ = c.sendJSON(wsOut{Type: "error", Info: "enqueue_failed"})
					return
				}

				// try immediate match
				game, err := mm.GetMatch(ctx, db)
				switch {
				case err != nil:
					log.Printf("GetMatch error: %T: %v", err, err)
				case game == nil:
					log.Print("GetMatch: no match available (nil, nil)")
				default:
					log.Printf("GetMatch: matched %s vs %s (mode=%s)", game.Player1Username, game.Player2Username, game.Mode)
				}
				if err != nil {
					_ = c.sendJSON(wsOut{Type: "error", Info: "match_failed"})
					return
				}
				if game != nil {
					// notify both, promote to in-game maps
					notifyBoth(game)
				} else {
					// ack and keep the socket open
					_ = c.sendJSON(wsOut{Type: "queued"})
				}

			case "update_score":
				// lookup opponent
				opponent.Lock()
				oppUsername, ok := opponent.m[thisUsername]
				opponent.Unlock()
				if !ok || oppUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}
				// send to opponent if connected
				ingame.Lock()
				oppConn := ingame.m[oppUsername]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{
						Type:         "score_update",
						FromUsername: thisUsername,
						Score:        in.NewScore,
					})
				}
			case "send_click":
				if thisUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				// lookup opponent
				opponent.Lock()
				oppUsername, ok := opponent.m[thisUsername]
				opponent.Unlock()
				if !ok || oppUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}

				// send to opponent if connected
				ingame.Lock()
				oppConn := ingame.m[oppUsername]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{
						Type:         "receive_click",
						FromUsername: thisUsername,
						Timestamp:    in.Timestamp,
						CoordX:       in.CoordX,
						CoordY:       in.CoordY,
					})
				}

			case "emote":
				// lookup opponent
				opponent.Lock()
				oppUsername, ok := opponent.m[thisUsername]
				opponent.Unlock()
				if !ok || oppUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}

				ingame.Lock()
				oppConn := ingame.m[oppUsername]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{
						Type:         "emote",
						FromUsername: thisUsername,
						EmoteID:      in.EmoteID,
					})
				}

			case "end":
				if thisUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}

				// If this connection was tracked as in-game locally, unregister it.
				if isInGame {
					unregisterInGame(thisUsername, c)
					isInGame = false
				}

				// Notify opponent if present and connected.
				opponent.Lock()
				oppUsername, ok := opponent.m[thisUsername]
				opponent.Unlock()

				if ok && oppUsername != "" {
					ingame.Lock()
					oppConn := ingame.m[oppUsername]
					ingame.Unlock()
					if oppConn != nil {
						// send to caller and opponent; retry once on failure
						if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to player %s: %v", thisUsername, err)
							// try once more
							_ = c.sendJSON(wsOut{Type: "ended"})
						}
						if err := oppConn.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to opponent %s: %v", oppUsername, err)
							// try once more
							_ = oppConn.sendJSON(wsOut{Type: "ended"})
						}
						// remove both players from in-game/opponent maps
						removePlayerFromGame(thisUsername)
						removePlayerFromGame(oppUsername)
					} else {
						// Opponent known but not connected; still acknowledge to caller.
						if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to player %s: %v", thisUsername, err)
						}
						// ensure mappings are removed
						removePlayerFromGame(thisUsername)
						removePlayerFromGame(oppUsername)
					}
				} else {
					// No opponent recorded; still acknowledge end to caller.
					if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
						log.Printf("match_ws: failed to send ended to player %s: %v", thisUsername, err)
					}
					// ensure any stale mappings for this player are removed
					removePlayerFromGame(thisUsername)
				}

				// Always record game end in DB (best-effort). Log errors but don't crash.
				if err := mm.EndGame(ctx, db, thisUsername); err != nil {
					log.Printf("match_ws: EndGame failed for player %s: %v", thisUsername, err)
				}

			case "dequeue":
				if thisUsername == "" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				if isWaiting {
					unregisterWaiting(thisUsername, c)
					isWaiting = false
					if err := mm.Dequeue(ctx, db, thisUsername); err != nil {
						_ = c.sendJSON(wsOut{Type: "error", Info: "dequeue_failed"})
						return
					}
				}
				_ = c.sendJSON(wsOut{Type: "dequeued"})

			default:
				_ = c.sendJSON(wsOut{Type: "error", Info: "unknown_type"})
			}

			// mark state change to in-game for this connection once matched
			if !isInGame && isPlayerInGame(thisUsername) {
				isInGame = true
				// if they were waiting, clear waiting state
				if isWaiting {
					unregisterWaiting(thisUsername, c)
					isWaiting = false
				}
			}
		}
	}
}

// notifyBoth now also moves both connections into in-game maps.
func notifyBoth(g *mm.Game) {
	waiting.Lock()
	c1 := waiting.m[g.Player1Username]
	c2 := waiting.m[g.Player2Username]
	waiting.Unlock()

	msg := wsOut{
		Type:            "match_found",
		Mode:            g.Mode,
		GameID:          g.ID,
		Player1Username: g.Player1Username,
		Player2Username: g.Player2Username,
		Seed:            g.Seed,
	}

	log.Printf("match: %s vs %s game=%d", g.Player1Username, g.Player2Username, g.ID)

	if c1 != nil {
		_ = c1.sendJSON(msg)
	}
	if c2 != nil && c2 != c1 {
		_ = c2.sendJSON(msg)
	}
	// move both to in-game registry for relays (score updates, etc.)
	registerInGame(g.Player1Username, g.Player2Username, c1, c2)
}

// helper: is a player currently in ingame map?
func isPlayerInGame(username string) bool {
	if username == "" {
		return false
	}
	ingame.Lock()
	_, ok := ingame.m[username]
	ingame.Unlock()
	return ok
}
