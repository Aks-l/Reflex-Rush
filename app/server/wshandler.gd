extends Node
class_name WSHandlers

static func connect_mm(MM_URL: String) -> WebSocketPeer:
	var ws = WebSocketPeer.new()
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

static func join_mm_casual(ws:WebSocketPeer, player_id:int):
	var req = {
			"type": "queue_me",
			"game_mode": "casual",
			"player_id": player_id,
		}
	var payload = JSON.stringify(req)
	print("WS -> ", payload)
	ws.send_text(payload)

static func join_mm_ranked(ws:WebSocketPeer, player_id:int):
	var req = {
			"type": "queue_me",
			"game_mode": "versus",
			"player_id": player_id,
		}
	var payload = JSON.stringify(req)
	print("WS -> ", payload)
	ws.send_text(payload)

static func send_score(ws:WebSocketPeer, player_id: int, new_score: float):
	var req = {
			"type": "update_score",
			"player_id": player_id,
			"new_score": new_score
	}
	var payload = JSON.stringify(req)
	ws.send_text(payload)
	print("WS -> ", payload)

static func send_click(ws:WebSocketPeer, player_id: int, timestamp: float, coordinate: Vector2):
	var req = {
		"type": "send_click",
		"player_id": player_id,
		"timestamp": timestamp,
		"coordx": coordinate.x,
		"coordy": coordinate.y
		}
	var payload = JSON.stringify(req)
	if ws:
		ws.send_text(payload)
		print("WS -> ", payload)

static func send_emote(ws:WebSocketPeer, player_id: int, emote: int):
	var req = {
		"type": "emote",
		"player_id": player_id,
		"emote_id": emote
	}
	var payload = JSON.stringify(req)
	if ws:
		ws.send_text(payload)
		print("WS -> ", payload)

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

static func end_game(ws:WebSocketPeer, player_id:int):
	var req = {
		"type": "end",
		"player_id": player_id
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

static func dequeue(ws:WebSocketPeer, playerid: int):
	var req = {
		"type": "dequeue",
		"player_id": playerid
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
