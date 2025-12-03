extends Node
class_name WSHandlers

##Connect to matchmaking server via WebSocket
static func connect_mm(MM_URL: String) -> WebSocketPeer:
	var ws = WebSocketPeer.new()
	
	# Set handshake headers including auth
	if Globals.is_authenticated():
		ws.handshake_headers = PackedStringArray([
			"Authorization: " + Globals.session_token
		])
		print("WebSocket connecting with Authorization header")
		print("  Token (first 30 chars): ", Globals.session_token.substr(0, 30))
		print("  Session expires at: ", Globals.session_expires_at)
		print("  Current time: ", Time.get_unix_time_from_system())
		print("  Is valid: ", Globals.is_authenticated())
	else:
		print("WebSocket connecting without authentication")
		print("  Token empty: ", Globals.session_token.is_empty())
		print("  Expires at: ", Globals.session_expires_at)
	
	print("WebSocket URL: ", MM_URL)
	
	var err = ws.connect_to_url(MM_URL)
	if err != OK:
		print("WebSocket connect_to_url failed with error: ", err)
		return null

	var max_attempts := 100  # More attempts
	var attempts := 0
	
	while ws.get_ready_state() == WebSocketPeer.STATE_CONNECTING and attempts < max_attempts:
		ws.poll()
		attempts += 1
		# Small delay to allow connection time
		OS.delay_msec(50)  # 50ms delay per attempt = max 5 seconds

	print("WebSocket connection attempts: %d, final state: %d" % [attempts, ws.get_ready_state()])
	
	if ws.get_ready_state() != WebSocketPeer.STATE_OPEN:
		push_error("WebSocket failed to open (state=%s)" % ws.get_ready_state())
		return null
		
	return ws

##Join casual matchmaking queue
static func join_mm_casual(ws:WebSocketPeer):
	var req = {
			"type": "queue_me",
			"game_mode": "casual",
		}
	var payload = JSON.stringify(req)
	print("WS -> ", payload)
	ws.send_text(payload)

##Join ranked matchmaking queue
static func join_mm_ranked(ws:WebSocketPeer):
	var req = {
			"type": "queue_me",
			"game_mode": "versus",
		}
	var payload = JSON.stringify(req)
	print("WS -> ", payload)
	ws.send_text(payload)

##Send updated score to server
static func send_score(ws:WebSocketPeer, new_score: float):
	var req = {
			"type": "update_score",
			"new_score": new_score
	}
	var payload = JSON.stringify(req)
	ws.send_text(payload)
	print("WS -> ", payload)

##Send click event to server
static func send_click(ws:WebSocketPeer, timestamp: float, coordinate: Vector2):
	var req = {
		"type": "send_click",
		"timestamp": timestamp,
		"coordx": coordinate.x,
		"coordy": coordinate.y
		}
	var payload = JSON.stringify(req)
	if ws:
		ws.send_text(payload)
		print("WS -> ", payload)

##Send emote to server
static func send_emote(ws:WebSocketPeer, emote: int):
	var req = {
		"type": "emote",
		"emote_id": emote
	}
	var payload = JSON.stringify(req)
	if ws:
		ws.send_text(payload)
		print("WS -> ", payload)

##Receive incoming messages from server
static func recieve_messages(ws:WebSocketPeer) -> Dictionary:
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
		return v
	return {}

static func end_game(ws:WebSocketPeer):
	var req = {
		"type": "end"
	}
	var payload = JSON.stringify(req)
	if not ws:
		print("WS end_game: no websocket")
		return

	# Ensure socket is open; poll a few times and retry send if necessary
	var attempts := 0
	while attempts < 3:
		ws.poll()
		if ws.get_ready_state() == WebSocketPeer.STATE_OPEN:
			var err = ws.send_text(payload)
			print("WS -> ", payload, " (err=", err, ")")
			return
		attempts += 1
		OS.delay_msec(50)

	print("WS end_game: failed to send payload after retries: ", payload)

static func surrender(ws:WebSocketPeer):
	var req = {
		"type": "surrender"
	}
	var payload = JSON.stringify(req)
	if not ws:
		print("WS surrender: no websocket")
		return

	var attempts := 0
	while attempts < 3:
		ws.poll()
		if ws.get_ready_state() == WebSocketPeer.STATE_OPEN:
			var err = ws.send_text(payload)
			print("WS -> ", payload, " (err=", err, ")")
			return
		attempts += 1
		OS.delay_msec(50)

	print("WS surrender: failed to send payload after retries: ", payload)

static func dequeue(ws:WebSocketPeer):
	var req = {
		"type": "dequeue"
	}
	var payload = JSON.stringify(req)
	if ws:
		ws.send_text(payload)
		print("WS -> ", payload)	

static func close_connection(ws:WebSocketPeer) -> WebSocketPeer:
	if ws and  ws.get_ready_state() != WebSocketPeer.STATE_CLOSED:
		ws.close()
		while ws.get_ready_state() != WebSocketPeer.STATE_CLOSED:
			ws.poll()
	return null
