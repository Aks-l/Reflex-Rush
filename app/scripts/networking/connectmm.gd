# res://ui/MultiplayerMenu.gd
extends Control

const MM_URL = Globals.ws_ip

@onready var status = %Status
@export var mode: String

var ws = MatchContext.ws

var _queued_sent = false
var _connecting = false
var _expected_close = false 

## Connect to websocket on queue
func _ready():
	status.text = "Ready"
	ws = WSHandlers.connect_mm(MM_URL)
	if ws == null:
		status.text = "Failed to connect to matchmaking server"
		print("WebSocket connection returned null")
	else:
		print("WebSocket connection established successfully")
		_connecting = true

## Performs the following every frame:
## Synchronises client with websocket
## Joins te matchmaking queue once
## Recieves incoming ws messages
## Adds to game is messge is of type "queue_me"
func _process(_dt):
	if ws == null:
		return
		
	var st = ws.get_ready_state()

	# Always poll while CONNECTING/OPEN/CLOSING so last frames are flushed.
	if st == WebSocketPeer.STATE_CONNECTING or st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
		ws.poll()

	# When socket first becomes OPEN, send queue request once.
	if st == WebSocketPeer.STATE_OPEN and not _queued_sent:
		if mode == "casual":
			WSHandlers.join_mm_casual(ws)
		elif mode == "ranked":
			WSHandlers.join_mm_ranked(ws)
		else: assert(false, "unrecognized game mode")
		_queued_sent = true
		status.text = "Queued. Waiting for opponent…"

	# Drain packets while OPEN or CLOSING (don't miss last message)
	if st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
		var resp = WSHandlers.recieve_messages(ws)
		var msg = resp if typeof(resp) == TYPE_DICTIONARY else {}
		if msg: _on_ws_msg(msg)

	# Handle close/error states (after draining packets)
	if st == WebSocketPeer.STATE_CLOSING:
		if not _expected_close:
			status.text = "Closing matchmaking…"
			
	elif st == WebSocketPeer.STATE_CLOSED and _connecting:
		var code = ws.get_close_code()
		var reason = ws.get_close_reason()
		# Suppress the “closed” line when we intentionally closed after a match
		if not _expected_close and !(code == 1000 and reason == "matched"):
			status.text = "Matchmaking closed (%s) %s" % [str(code), reason]
		_connecting = false
		_expected_close = false

func _on_ws_msg(msg):
	match str(msg.get("type", "")):
		"queued":
			status.text = "Still waiting…"
		"match_found":
			var MC = MatchContext
			MC.game_id = int(msg.get("game_id", 0))
			var player1_username = str(msg.get("player1_username", ""))
			var player2_username = str(msg.get("player2_username", ""))
			#Determine opponent username
			MC.opponent_username = player2_username if Globals.username == player1_username else player1_username
			MC.seed = int(msg.get("seed", 0))
			MC.server_ip = str(msg.get("server_ip", "localhost"))
			MC.server_port = int(msg.get("server_port", 3456))
			MC.mode = msg.get("game_mode", "")
			print("Match found! Opponent: ", MC.opponent_username, " | Server: ", MC.server_ip, ":", MC.server_port, " | Mode: ", MC.mode)

			# Record match to limiter now that match is actually found
			var is_ranked = (MC.mode == "versus")  # versus mode is ranked, casual is not
			MatchLimiter.record_match(is_ranked)

			status.text = "Match found! Joining server…"
			_connect_to_game_server()

			# Tell the state machine the close is intentional/expected.
			_expected_close = true
			# Let the client close AFTER processing the message.
		"error":
			var info = str(msg.get("info", ""))
			if info == "no_ranked_games":
				status.text = "No ranked games remaining today"
			else:
				status.text = "Matchmaking error: %s" % info

func _connect_to_game_server():
	print("Successfully connected to game server!")
	status.text = "Connected. Loading match…"
	var p := load("res://scenes/gameplay/game.tscn") as PackedScene
	var game := p.instantiate()
	if game.has_method("_set_seed"):
		game._set_seed(MatchContext.seed)
	game.is_multiplayer = true
	MatchContext.ws = ws
	get_tree().root.add_child(game)
	if get_tree().current_scene:
		get_tree().current_scene.queue_free()
		get_tree().current_scene = game
