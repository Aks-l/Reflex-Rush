package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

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
	GameID    int64 `json:"game_id,omitempty"`
	Player1ID int64 `json:"player1_id,omitempty"`
	Player2ID int64 `json:"player2_id,omitempty"`
	Seed      int64 `json:"seed,omitempty"`

	// score_update fanout
	FromID int64   `json:"from_id,omitempty"`
	Score  float32 `json:"score,omitempty"`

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

// players waiting to be matched (player_id -> conn)
var waiting = struct {
	sync.Mutex
	m map[int64]*client
}{m: make(map[int64]*client)}

// active in-game connections (player_id -> conn)
var ingame = struct {
	sync.Mutex
	m map[int64]*client
}{m: make(map[int64]*client)}

// opponent lookup once in game (player_id -> opponent_id)
var opponent = struct {
	sync.Mutex
	m map[int64]int64
}{m: make(map[int64]int64)}

func registerWaiting(id int64, c *client) {
	waiting.Lock()
	// replace any old socket for same player
	if prev := waiting.m[id]; prev != nil && prev != c {
		_ = prev.ws.Close(websocket.StatusNormalClosure, "replaced")
	}
	waiting.m[id] = c
	waiting.Unlock()
	log.Printf("wait: +%d", id)
}

func unregisterWaiting(id int64, c *client) {
	waiting.Lock()
	if waiting.m[id] == c {
		delete(waiting.m, id)
	}
	waiting.Unlock()
	log.Printf("wait: -%d", id)
}

func registerInGame(p1, p2 int64, c1, c2 *client) {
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
func unregisterInGame(id int64, c *client) {
	ingame.Lock()
	if ingame.m[id] == c {
		delete(ingame.m, id)
	}
	ingame.Unlock()

	opponent.Lock()
	delete(opponent.m, id)
	opponent.Unlock()
}

// removePlayerFromGame forcefully removes a player and its opponent mapping
func removePlayerFromGame(id int64) {
	if id == 0 {
		return
	}
	ingame.Lock()
	delete(ingame.m, id)
	ingame.Unlock()

	opponent.Lock()
	other, ok := opponent.m[id]
	delete(opponent.m, id)
	if ok && other != 0 {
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
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"}, // tighten in prod
		})
		if err != nil {
			return
		}
		defer ws.Close(websocket.StatusNormalClosure, "")

		ctx := r.Context()
		c := &client{ws: ws}

		// Track this connection's player (once known) for cleanup
		var thisPlayer int64
		var isWaiting bool
		var isInGame bool

		defer func() {
			if isWaiting {
				unregisterWaiting(thisPlayer, c)
				// also remove from DB queue
				_ = mm.Dequeue(context.Background(), db, thisPlayer)
			}
			if isInGame {
				unregisterInGame(thisPlayer, c)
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
				// require id once
				if in.PlayerID == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "missing_player_id"})
					continue
				}
				thisPlayer = in.PlayerID

				// require existing game mode
				if in.Mode != "versus" && in.Mode != "casual" {
					_ = c.sendJSON(wsOut{Type: "error", Info: "invalid_mode"})
					continue
				}

				// register as waiting and enqueue in DB
				registerWaiting(in.PlayerID, c)
				isWaiting = true
				if err := mm.Enqueue(ctx, db, in.PlayerID, in.Mode); err != nil {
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
					log.Printf("GetMatch: matched %d vs %d (mode=%s)", game.Player1ID, game.Player2ID, game.Mode)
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
				// must already be in-game to relay
				if thisPlayer == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				// lookup opponent
				opponent.Lock()
				oppID, ok := opponent.m[thisPlayer]
				opponent.Unlock()
				if !ok || oppID == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}
				// send to opponent if connected
				ingame.Lock()
				oppConn := ingame.m[oppID]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{
						Type:   "score_update",
						FromID: thisPlayer,
						Score:  in.NewScore,
					})
				}
			case "send_click":

				if thisPlayer == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				// lookup opponent
				opponent.Lock()
				oppID, ok := opponent.m[thisPlayer]
				opponent.Unlock()
				if !ok || oppID == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}

				// send to opponent if connected
				ingame.Lock()
				oppConn := ingame.m[oppID]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{
						Type:      "receive_click",
						Timestamp: in.Timestamp,
						CoordX:    in.CoordX,
						CoordY:    in.CoordY,
					})
				}
				// _ = mm.UpdateScore(ctx, db, thisPlayer, in.NewScore)

			case "emote":
				if thisPlayer == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				// lookup opponent
				opponent.Lock()
				oppID, ok := opponent.m[thisPlayer]
				opponent.Unlock()
				if !ok || oppID == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
					continue
				}

				ingame.Lock()
				oppConn := ingame.m[oppID]
				ingame.Unlock()
				if oppConn != nil {
					_ = oppConn.sendJSON(wsOut{

						Type:    "emote",
						FromID:  thisPlayer,
						EmoteID: in.EmoteID,
					})
				}

			case "end":
				if thisPlayer == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}

				// If this connection was tracked as in-game locally, unregister it.
				if isInGame {
					unregisterInGame(thisPlayer, c)
					isInGame = false
				}

				// Notify opponent if present and connected.
				opponent.Lock()
				oppID, ok := opponent.m[thisPlayer]
				opponent.Unlock()

				if ok && oppID != 0 {
					ingame.Lock()
					oppConn := ingame.m[oppID]
					ingame.Unlock()
					if oppConn != nil {
						// send to caller and opponent; retry once on failure
						if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to player %d: %v", thisPlayer, err)
							// try once more
							_ = c.sendJSON(wsOut{Type: "ended"})
						}
						if err := oppConn.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to opponent %d: %v", oppID, err)
							// try once more
							_ = oppConn.sendJSON(wsOut{Type: "ended"})
						}
						// remove both players from in-game/opponent maps
						removePlayerFromGame(thisPlayer)
						removePlayerFromGame(oppID)
					} else {
						// Opponent known but not connected; still acknowledge to caller.
						if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
							log.Printf("match_ws: failed to send ended to player %d: %v", thisPlayer, err)
						}
						// ensure mappings are removed
						removePlayerFromGame(thisPlayer)
						removePlayerFromGame(oppID)
					}
				} else {
					// No opponent recorded; still acknowledge end to caller.
					if err := c.sendJSON(wsOut{Type: "ended"}); err != nil {
						log.Printf("match_ws: failed to send ended to player %d: %v", thisPlayer, err)
					}
					// ensure any stale mappings for this player are removed
					removePlayerFromGame(thisPlayer)
				}

				// Always record game end in DB (best-effort). Log errors but don't crash.
				if err := mm.EndGame(ctx, db, in.PlayerID); err != nil {
					log.Printf("match_ws: EndGame failed for player %d: %v", in.PlayerID, err)
				}

			case "dequeue":
				if thisPlayer == 0 {
					_ = c.sendJSON(wsOut{Type: "error", Info: "not_identified"})
					continue
				}
				if isWaiting {
					unregisterWaiting(thisPlayer, c)
					isWaiting = false
					if err := mm.Dequeue(ctx, db, thisPlayer); err != nil {
						_ = c.sendJSON(wsOut{Type: "error", Info: "dequeue_failed"})
						return
					}
				}
				_ = c.sendJSON(wsOut{Type: "dequeued"})

			default:
				_ = c.sendJSON(wsOut{Type: "error", Info: "unknown_type"})
			}

			// mark state change to in-game for this connection once matched
			if !isInGame && isPlayerInGame(thisPlayer) {
				isInGame = true
				// if they were waiting, clear waiting state
				if isWaiting {
					unregisterWaiting(thisPlayer, c)
					isWaiting = false
				}
			}
		}
	}
}

// notifyBoth now also moves both connections into in-game maps.
func notifyBoth(g *mm.Game) {
	waiting.Lock()
	c1 := waiting.m[g.Player1ID]
	c2 := waiting.m[g.Player2ID]
	waiting.Unlock()

	msg := wsOut{
		Type:      "match_found",
		Mode:      g.Mode,
		GameID:    g.ID,
		Player1ID: g.Player1ID,
		Player2ID: g.Player2ID,
		Seed:      g.Seed,
	}

	log.Printf("match: p1=%d p2=%d game=%d", g.Player1ID, g.Player2ID, g.ID)

	if c1 != nil {
		_ = c1.sendJSON(msg)
	}
	if c2 != nil && c2 != c1 {
		_ = c2.sendJSON(msg)
	}
	// move both to in-game registry for relays (score updates, etc.)
	registerInGame(g.Player1ID, g.Player2ID, c1, c2)
}

// helper: is a player currently in ingame map?
func isPlayerInGame(pid int64) bool {
	if pid == 0 {
		return false
	}
	ingame.Lock()
	_, ok := ingame.m[pid]
	ingame.Unlock()
	return ok
}
