# res://ui/MultiplayerMenu.gd
extends Control

const MM_URL = "ws://localhost:8080/ws/match"

@onready var status = %Status

var ws = WebSocketPeer.new()
var mp = ENetMultiplayerPeer.new()

var _queued_sent = false
var _connecting = false
var _expected_close = false   # <— added

func _ready():
	status.text = "Ready"
	_on_Play_pressed()

func _process(_dt):
	var st = ws.get_ready_state()

	# Always poll while CONNECTING/OPEN/CLOSING so last frames are flushed.
	if st == WebSocketPeer.STATE_CONNECTING or st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
		ws.poll()

	# When socket first becomes OPEN, send queue request once.
	if st == WebSocketPeer.STATE_OPEN and not _queued_sent:
		var MC = MatchContext
		var req = {
			"type": "queue_me",
			"player_id": MC.player_id,
		}
		var payload = JSON.stringify(req)
		print("WS -> ", payload)
		ws.send_text(payload)
		_queued_sent = true
		status.text = "Queued. Waiting for opponent…"

	# Drain packets while OPEN or CLOSING (don't miss last message)
	if st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
		while ws.get_available_packet_count() > 0:
			var bytes = ws.get_packet()
			var raw = bytes.get_string_from_utf8()
			print("WS <- ", raw)
			var jp = JSON.new()
			var perr = jp.parse(raw)
			if perr != OK:
				push_warning("JSON parse error: %s" % jp.get_error_message())
				continue
			var v = jp.data
			var msg = v if typeof(v) == TYPE_DICTIONARY else {}
			_on_ws_msg(msg)

	# Handle close/error states (after draining packets)
	if st == WebSocketPeer.STATE_CLOSING:
		# Optional: only show while we’re actually waiting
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

func _on_Play_pressed():
	status.text = "Connecting to matchmaking…"
	_queued_sent = false
	_connecting = true
	_expected_close = false

	var err = ws.connect_to_url(MM_URL)
	if err != OK:
		status.text = "Matchmaking connect failed: %s" % str(err)
		_connecting = false
		return
	# Wait for STATE_OPEN in _process before sending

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
			MC.server_ip = str(msg.get("server_ip", "127.0.0.1"))
			MC.server_port = int(msg.get("server_port", 3456))

			status.text = "Match found! Joining server…"
			_connect_to_game_server()

			# Tell the state machine the close is intentional/expected.
			_expected_close = true
			# Let the client close AFTER processing the message.
			ws.close(1000, "matched")
		"error":
			status.text = "Matchmaking error: %s" % str(msg.get("info", ""))

func _connect_to_game_server():
	var MC = MatchContext
	var err = mp.create_client(MC.server_ip, MC.server_port)
	if err != OK:
		status.text = "Game server connect failed"
		return

	var mpapi = get_tree().get_multiplayer()
	mpapi.multiplayer_peer = mp

	mpapi.connected_to_server.connect(func ():
		status.text = "Connected. Loading match…"
		get_tree().change_scene_to_file("res://scenes/Game.tscn")
	)
	mpapi.connection_failed.connect(func ():
		status.text = "Failed to reach server."
	)
