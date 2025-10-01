# res://ui/MultiplayerMenu.gd
extends Control

const MM_URL := "ws://localhost:8080/ws/match"

@onready var status: Label = %Status

var ws := WebSocketPeer.new()
var mp := ENetMultiplayerPeer.new()

var _queued_sent := false
var _connecting := false

func _ready():
	status.text = "Ready"
	_on_Play_pressed()

func _process(_dt):
	# Always poll while connecting/open
	var st := ws.get_ready_state()
	if st == WebSocketPeer.STATE_CONNECTING or st == WebSocketPeer.STATE_OPEN:
		ws.poll()

	# When the socket becomes OPEN the first time, send queue request
	if st == WebSocketPeer.STATE_OPEN and not _queued_sent:
		var MC = MatchContext
		var req = {
			"type": "queue_me",
			"player_id": MC.player_id,
		} 
		ws.send_text(JSON.stringify(req))
		print("sent: " + JSON.stringify(req))
		_queued_sent = true
		status.text = "Queued. Waiting for opponent…"

	# Read all incoming packets
	if st == WebSocketPeer.STATE_OPEN:
		while ws.get_available_packet_count() > 0:
			var raw := ws.get_packet().get_string_from_utf8()
			var parsed = JSON.parse_string(raw)
			var msg: Dictionary = parsed if typeof(parsed) == TYPE_DICTIONARY else {}
			_on_ws_msg(msg)

	# Handle close/error states
	if st == WebSocketPeer.STATE_CLOSING:
		status.text = "Closing matchmaking…"
	elif st == WebSocketPeer.STATE_CLOSED and _connecting:
		var code := ws.get_close_code()
		var reason := ws.get_close_reason()
		status.text = "Matchmaking closed (%s) %s" % [str(code), reason]
		_connecting = false

func _on_Play_pressed():
	status.text = "Connecting to matchmaking…"
	_queued_sent = false
	_connecting = true
	var err := ws.connect_to_url(MM_URL)
	if err != OK:
		status.text = "Matchmaking connect failed: %s" % str(err)
		_connecting = false
		return
	# Do NOT send yet—wait in _process until STATE_OPEN

func _on_ws_msg(msg: Dictionary):
	match msg.get("type", ""):
		"queued":
			status.text = "Still waiting…"
		"match_found":
			var MC = MatchContext
			MC.game_id = int(msg.get("game_id", 0))
			var p1 = int(msg.get("player1_id", 0))
			var p2 = int(msg.get("player2_id", 0))
			MC.opponent_id = p2 if (MC.my_player_id == p1) else p1
			MC.server_ip = str(msg.get("server_ip", "127.0.0.1"))
			MC.server_port = int(msg.get("server_port", 3456))

			status.text = "Match found! Joining server…"
			_connect_to_game_server()
			ws.close(1000, "matched")
		"error":
			status.text = "Matchmaking error: %s" % msg.get("info", "")

func _connect_to_game_server():
	var MC = MatchContext
	var err := mp.create_client(MC.server_ip, MC.server_port)
	if err != OK:
		status.text = "Game server connect failed"
		return
	var mpapi := get_tree().get_multiplayer()
	mpapi.multiplayer_peer = mp
	mpapi.connected_to_server.connect(func ():
		status.text = "Connected. Loading match…"
		get_tree().change_scene_to_file("res://scenes/Game.tscn")
	)
	mpapi.connection_failed.connect(func ():
		status.text = "Failed to reach server."
	)
