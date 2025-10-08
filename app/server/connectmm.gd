# res://ui/MultiplayerMenu.gd
extends Control

const MM_URL = "ws://localhost:8080/ws/match"

@onready var status = %Status

var ws: WebSocketPeer
var mpws := WebSocketMultiplayerPeer.new()

var _queued_sent = false
var _connecting = false
var _expected_close = false 

func _ready():
	status.text = "Ready"
	print("Attempting to connect to matchmaking server: ", MM_URL)
	ws = WSHandlers.connect_mm(MM_URL)
	if ws == null:
		status.text = "Failed to connect to matchmaking server"
		print("WebSocket connection returned null")
	else:
		print("WebSocket connection established successfully")
		_connecting = true

var _last_ws_state = -1

func _process(_dt):
	if ws == null:
		return
		
	var st = ws.get_ready_state()
	
	# Debug state changes
	if st != _last_ws_state:
		print("WebSocket state changed from %d to %d" % [_last_ws_state, st])
		_last_ws_state = st

	# Always poll while CONNECTING/OPEN/CLOSING so last frames are flushed.
	if st == WebSocketPeer.STATE_CONNECTING or st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
		ws.poll()

	# When socket first becomes OPEN, send queue request once.
	if st == WebSocketPeer.STATE_OPEN and not _queued_sent:
		var MC = MatchContext
		WSHandlers.join_mm(ws, MC.player_id)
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
			var p1 = int(msg.get("player1_id", 0))
			var p2 = int(msg.get("player2_id", 0))
			MC.opponent_id = (p2 if MC.player_id == p1 else p1)
			MC.seed = int(msg.get("seed", 0))
			MC.server_ip = str(msg.get("server_ip", "localhost"))
			MC.server_port = int(msg.get("server_port", 3456))

			status.text = "Match found! Joining server…"
			_connect_to_game_server()

			# Tell the state machine the close is intentional/expected.
			_expected_close = true
			# Let the client close AFTER processing the message.
		"error":
			status.text = "Matchmaking error: %s" % str(msg.get("info", ""))

func _connect_to_game_server():
	var MC:= MatchContext
	print("Successfully connected to game server!")
	status.text = "Connected. Loading match…"
	var p := load("res://game.tscn") as PackedScene
	var game := p.instantiate()
	if game.has_method("set_seed"):
		game.set_seed(MC.seed)
	if game.has_method("set_ws"):
		game.set_ws(ws)
	get_tree().root.add_child(game)
	if get_tree().current_scene:
		get_tree().current_scene.queue_free()
		get_tree().current_scene = game
