package handlers

import (
	"authmodule/pkg/authmodule"
	Util "backend-API/Utils"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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

// score tracking (username -> score)
var scores = struct {
	sync.Mutex
	m map[string]float32
}{m: make(map[string]float32)}

func registerWaiting(username string, c *client) {
	waiting.Lock()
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

// isPlayerInGame checks if player is currently in a game
//
// Params:
//   - username: the username to check
//
// Returns:
//   - bool: true if player is in a game, false otherwise
func isPlayerInGame(username string) bool {
	if username == "" {
		return false
	}
	ingame.Lock()
	_, ok := ingame.m[username]
	ingame.Unlock()
	return ok
}

// getOpponent retrieves the opponent's username for the given player.
//
// Params:
//   - username: the username to get the opponent for
//
// Returns:
//   - string: the opponent's username
//   - bool: true if an opponent was found, false otherwise
func getOpponent(username string) (string, bool) {
	opponent.Lock()
	oppUsername, ok := opponent.m[username]
	opponent.Unlock()
	return oppUsername, ok && oppUsername != ""
}

// getOpponentConn retrieves the opponent's client connection.
//
// Params:
//   - oppUsername: the opponent's username
//
// Returns:
//   - *client: the opponent's client connection, or nil if not found
func getOpponentConn(oppUsername string) *client {
	ingame.Lock()
	oppConn := ingame.m[oppUsername]
	ingame.Unlock()
	return oppConn
}

// cleanupScores removes the given usernames from the score tracking map.
//
// Params:
//   - usernames: the usernames to remove from score tracking
func cleanupScores(usernames ...string) {
	scores.Lock()
	for _, u := range usernames {
		delete(scores.m, u)
	}
	scores.Unlock()
}

// sendToOpponent sends a message to the opponent if they exist and are connected.
//
// Params:
//   - thisUsername: the username of the sender
//   - msg: the message to send
//
// Returns:
//   - string: the opponent's username
//   - bool: true if the message was sent successfully
func sendToOpponent(thisUsername string, msg wsOut) (string, bool) {
	oppUsername, ok := getOpponent(thisUsername)
	if !ok {
		return "", false
	}
	if oppConn := getOpponentConn(oppUsername); oppConn != nil {
		_ = oppConn.sendJSON(msg)
	}
	return oppUsername, true
}

// requireInMatch checks if player is in a match, sends error if not.
//
// Params:
//   - c: the client connection
//   - thisUsername: the username of the player
//
// Returns:
//   - string: the opponent's username
//   - bool: true if player is in a match, false otherwise
func requireInMatch(c *client, thisUsername string) (string, bool) {
	oppUsername, ok := getOpponent(thisUsername)
	if !ok {
		_ = c.sendJSON(wsOut{Type: "error", Info: "not_in_match"})
		return "", false
	}
	return oppUsername, true
}

// endMatch cleans up match state for both players and records winner.
// winnerUsername can be empty for ties/no winner
//
// Params:
//   - ctx: context for DB operations
//   - db: database connection
//   - thisUsername: the username of the player
//   - oppUsername: the username of the opponent
//   - winnerUsername: the username of the winner (can be empty for ties/no winner)
func endMatch(ctx context.Context, db *sql.DB, thisUsername, oppUsername, winnerUsername string) {
	removePlayerFromGame(thisUsername)
	if oppUsername != "" {
		removePlayerFromGame(oppUsername)
		cleanupScores(thisUsername, oppUsername)
	} else {
		cleanupScores(thisUsername)
	}

	if winnerUsername != "" {
		if err := mm.EndGame(ctx, db, winnerUsername); err != nil {
			log.Printf("match_ws: EndGame failed for winner %s: %v", winnerUsername, err)
		}
	}
}

// handleQueueMe processes a queue_me message to enqueue player for matchmaking
//
// Params:
//   - ctx: context for DB operations
//   - db: database connection
//   - c: the client connection
//   - in: the incoming wsIn message
//   - thisUsername: the username of the player
//   - isWaiting: pointer to bool tracking if player is currently waiting
//
// Returns:
//   - error: any error encountered during processing
//
// Possible errors:
//   - enqueue_failed: if enqueuing the player failed
//   - match_failed: if retrieving a match failed
//   - no_ranked_games: if user has no ranked games remaining
func handleQueueMe(ctx context.Context, db *sql.DB, c *client, in wsIn, thisUsername string, isWaiting *bool) error {
	if in.Mode != "versus" && in.Mode != "casual" {
		_ = c.sendJSON(wsOut{Type: "error", Info: "invalid_mode"})
		return nil
	}

	if in.Mode == "versus" {
		canPlay, err := CanPlayRanked(ctx, db, thisUsername)
		if err != nil {
			log.Printf("handleQueueMe: CanPlayRanked error for %s: %v", thisUsername, err)
			_ = c.sendJSON(wsOut{Type: "error", Info: "limit_check_failed"})
			return err
		}
		if !canPlay {
			_ = c.sendJSON(wsOut{Type: "error", Info: "no_ranked_games"})
			return nil
		}
	}

	registerWaiting(thisUsername, c)
	*isWaiting = true

	if err := mm.Enqueue(ctx, db, thisUsername, in.Mode); err != nil {
		_ = c.sendJSON(wsOut{Type: "error", Info: "enqueue_failed"})
		return err
	}

	game, err := mm.GetMatch(ctx, db)
	switch {
	case err != nil:
		log.Printf("GetMatch error: %T: %v", err, err)
		_ = c.sendJSON(wsOut{Type: "error", Info: "match_failed"})
		return err
	case game == nil:
		log.Print("GetMatch: no match available (nil, nil)")
		_ = c.sendJSON(wsOut{Type: "queued"})
	default:
		log.Printf("GetMatch: matched %s vs %s (mode=%s)", game.Player1Username, game.Player2Username, game.Mode)
		notifyBoth(db, game)
	}
	return nil
}

// handleUpdateScore processes score updates and relays to opponent
//
// Params:
//   - c: the client connection
//   - in: the incoming wsIn message
//   - thisUsername: the username of the player
func handleUpdateScore(c *client, in wsIn, thisUsername string) {
	oppUsername, ok := requireInMatch(c, thisUsername)
	if !ok {
		return
	}

	scores.Lock()
	scores.m[thisUsername] = in.NewScore
	scores.Unlock()

	if oppConn := getOpponentConn(oppUsername); oppConn != nil {
		_ = oppConn.sendJSON(wsOut{
			Type:         "score_update",
			FromUsername: thisUsername,
			Score:        in.NewScore,
		})
	}
}

// handleSendClick relays click events to opponent for versus mode
//
// Params:
//   - c: the client connection
//   - in: the incoming wsIn message
//   - thisUsername: the username of the player
func handleSendClick(c *client, in wsIn, thisUsername string) {
	if _, ok := requireInMatch(c, thisUsername); !ok {
		return
	}

	sendToOpponent(thisUsername, wsOut{
		Type:         "receive_click",
		FromUsername: thisUsername,
		Timestamp:    in.Timestamp,
		CoordX:       in.CoordX,
		CoordY:       in.CoordY,
	})
}

// handleEmote relays emote events to opponent
//
// Params:
//   - c: the client connection
//   - in: the incoming wsIn message
//   - thisUsername: the username of the player
func handleEmote(c *client, in wsIn, thisUsername string) {
	if _, ok := requireInMatch(c, thisUsername); !ok {
		return
	}

	sendToOpponent(thisUsername, wsOut{
		Type:         "emote",
		FromUsername: thisUsername,
		EmoteID:      in.EmoteID,
	})
}

// handleSurrender processes surrender - notifies opponent they won by resignation
//
// Params:
//   - ctx: context for DB operations
//   - db: database connection
//   - c: the client connection
//   - thisUsername: the username of the player
//   - isInGame: pointer to bool tracking if player is currently in a game
func handleSurrender(ctx context.Context, db *sql.DB, c *client, thisUsername string, isInGame *bool) {
	// Get opponent info BEFORE any cleanup
	oppUsername, hasOpponent := getOpponent(thisUsername)
	var oppConn *client
	if hasOpponent {
		oppConn = getOpponentConn(oppUsername)
	}

	// Now clean up this player's state
	if *isInGame {
		unregisterInGame(thisUsername, c)
		*isInGame = false
	}

	_ = c.sendJSON(wsOut{Type: "ended", Info: "you_resigned"})

	if hasOpponent {
		// Notify opponent they won by resignation
		if oppConn != nil {
			_ = oppConn.sendJSON(wsOut{Type: "opponent_resigned"})
		}
		endMatch(ctx, db, thisUsername, oppUsername, oppUsername) // opponent wins
	} else {
		endMatch(ctx, db, thisUsername, "", "")
	}
}

// handleEnd processes normal game end - winner determined by scores
//
// Params:
//   - ctx: context for DB operations
//   - db: database connection
//   - c: the client connection
//   - thisUsername: the username of the player
//   - isInGame: pointer to bool tracking if player is currently in a game
func handleEnd(ctx context.Context, db *sql.DB, c *client, thisUsername string, isInGame *bool) {
	// Get opponent info BEFORE any cleanup
	oppUsername, hasOpponent := getOpponent(thisUsername)
	var oppConn *client
	if hasOpponent {
		oppConn = getOpponentConn(oppUsername)
	}

	//Clean-up
	if *isInGame {
		unregisterInGame(thisUsername, c)
		*isInGame = false
	}

	_ = c.sendJSON(wsOut{Type: "ended"})

	if hasOpponent {
		// Notify opponent
		if oppConn != nil {
			_ = oppConn.sendJSON(wsOut{Type: "ended"})
		}

		// Set winner
		scores.Lock()
		myScore := scores.m[thisUsername]
		oppScore := scores.m[oppUsername]
		scores.Unlock()

		var winnerUsername string
		if myScore > oppScore {
			winnerUsername = thisUsername
		} else if oppScore > myScore {
			winnerUsername = oppUsername
		}

		endMatch(ctx, db, thisUsername, oppUsername, winnerUsername)
	} else {
		endMatch(ctx, db, thisUsername, "", "")
	}
}

// handleDequeue removes player from matchmaking queue
//
// Params:
//   - ctx: context for DB operations
//   - db: database connection
//   - c: the client connection
//   - thisUsername: the username of the player
//   - isWaiting: pointer to bool tracking if player is currently waiting
func handleDequeue(ctx context.Context, db *sql.DB, c *client, thisUsername string, isWaiting *bool) {
	if *isWaiting {
		unregisterWaiting(thisUsername, c)
		*isWaiting = false
		if err := mm.Dequeue(ctx, db, thisUsername); err != nil {
			_ = c.sendJSON(wsOut{Type: "error", Info: "dequeue_failed"})
			return
		}
	}
	_ = c.sendJSON(wsOut{Type: "dequeued"})
}

// notifyBoth sends match_found to both players and moves them to in-game state
// Decrements remaining games for ranked mode
//
// Params:
//   - db: database connection for decrementing ranked games
//   - g: the game information
func notifyBoth(db *sql.DB, g *mm.Game) {
	waiting.Lock()
	c1 := waiting.m[g.Player1Username]
	c2 := waiting.m[g.Player2Username]
	waiting.Unlock()

	if g.Mode == "versus" {
		ctx := context.Background()
		if _, err := DecrementRankedGames(ctx, db, g.Player1Username); err != nil {
			log.Printf("match_ws: failed to decrement ranked games for %s: %v", g.Player1Username, err)
		}
		if _, err := DecrementRankedGames(ctx, db, g.Player2Username); err != nil {
			log.Printf("match_ws: failed to decrement ranked games for %s: %v", g.Player2Username, err)
		}
	}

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
	registerInGame(g.Player1Username, g.Player2Username, c1, c2)
}

// --------- main dispatcher ---------

// WSMux upgrades to WS, then routes per-message by "type".
//
// Supported types:
//   - queue_me
//   - update_score
//   - send_click
//   - emote
//   - surrender
//   - end
//   - dequeue
//
// Params:
//   - db: database connection
//
// Returns:
//   - http.HandlerFunc: the WebSocket handler function
//
// @Summary Matchmaking WebSocket
// @Description WebSocket endpoint for real-time matchmaking and in-game message exchange. Supports message types: queue_me, update_score, send_click, emote, surrender, end, dequeue. Requires Authorization header with valid session token.
// @Tags websocket
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {object} map[string]string "authentication required"
// @Router /ws/match [get]
func WSMux(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		Util.LogInfo(fmt.Sprintf("WebSocket: new connection from %s", r.RemoteAddr))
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

		var isWaiting bool
		var isInGame bool

		defer func() {
			if isWaiting {
				unregisterWaiting(thisUsername, c)
				_ = mm.Dequeue(context.Background(), db, thisUsername)
			}
			if isInGame {
				unregisterInGame(thisUsername, c)
			}
		}()

		for {
			_, data, err := ws.Read(ctx)
			if err != nil {
				return
			}
			var in wsIn
			if json.Unmarshal(data, &in) != nil {
				_ = c.sendJSON(wsOut{Type: "error", Info: "bad_json"})
				Util.LogError(fmt.Errorf("bad_json"), fmt.Sprintf("WebSocket: bad JSON from %s", thisUsername))
				continue
			}

			Util.LogInfo(fmt.Sprintf("WebSocket: received message of type %s from %s", in.Type, thisUsername))

			switch in.Type {
			case "queue_me":
				if err := handleQueueMe(ctx, db, c, in, thisUsername, &isWaiting); err != nil {
					return
				}
			case "update_score":
				handleUpdateScore(c, in, thisUsername)
			case "send_click":
				handleSendClick(c, in, thisUsername)
			case "emote":
				handleEmote(c, in, thisUsername)
			case "surrender":
				handleSurrender(ctx, db, c, thisUsername, &isInGame)
			case "end":
				handleEnd(ctx, db, c, thisUsername, &isInGame)
			case "dequeue":
				handleDequeue(ctx, db, c, thisUsername, &isWaiting)
			default:
				_ = c.sendJSON(wsOut{Type: "error", Info: "unknown_type"})
			}

			// Update state after handling message
			if !isInGame && isPlayerInGame(thisUsername) {
				isInGame = true
				if isWaiting {
					unregisterWaiting(thisUsername, c)
					isWaiting = false
				}
			}
		}
	}
}
