extends Node

const SAVE_PATH := "user://match_limits.json"
const TOTAL_LIMIT := 20
const RANKED_LIMIT := 10
const RESET_HOURS := 24

var _data := {}
var _server_ranked_left: int = -1  # -1 means not fetched yet

signal ranked_limits_updated(ranked_left: int)

func _init() -> void:
	_load_data()
	_check_reset()

## Load saved match data from file
func _load_data() -> void:
	if not FileAccess.file_exists(SAVE_PATH):
		_reset_data()
		return
	
	var file := FileAccess.open(SAVE_PATH, FileAccess.READ)
	if file == null:
		push_warning("Could not open match limits file")
		_reset_data()
		return
	
	var json_string := file.get_as_text()
	file.close()
	
	var json := JSON.new()
	var error := json.parse(json_string)
	
	if error != OK:
		push_warning("Failed to parse match limits JSON")
		_reset_data()
		return
	
	_data = json.data
	if not _data.has("last_reset") or not _data.has("total_played") or not _data.has("ranked_played"):
		_reset_data()

## Save match data to file
func _save_data() -> void:
	var file := FileAccess.open(SAVE_PATH, FileAccess.WRITE)
	if file == null:
		push_warning("Could not save match limits file")
		return
	
	file.store_string(JSON.stringify(_data))
	file.close()

## Reset daily counters
func _reset_data() -> void:
	_data = {
		"last_reset": Time.get_unix_time_from_system(),
		"total_played": 0,
		"ranked_played": 0
	}
	_save_data()

## Check if 24 hours have passed and reset if needed
func _check_reset() -> void:
	var current_time := Time.get_unix_time_from_system()
	var last_reset: float = _data.get("last_reset", 0.0)
	var hours_passed := (current_time - last_reset) / 3600.0
	
	if hours_passed >= RESET_HOURS:
		_reset_data()

## Record a match played
func record_match(_is_ranked: bool) -> void:
	_data["total_played"] = _data.get("total_played", 0) + 1
	_save_data()

## Get remaining total matches
func get_total_remaining() -> int:
	return max(0, TOTAL_LIMIT - _data.get("total_played", 0))

## Get remaining ranked matches
func get_ranked_remaining() -> int:
	if _server_ranked_left >= 0:
		return _server_ranked_left
	return max(0, RANKED_LIMIT - _data.get("ranked_played", 0))

## Check if can play any match
func can_play_any() -> bool:
	return get_total_remaining() > 0

## Check if can play ranked match
func can_play_ranked() -> bool:
	return get_total_remaining() > 0 and get_ranked_remaining() > 0

##Fetch ranked limits from server
func fetch_ranked_limits() -> void:
	if not Globals.is_authenticated() or Globals.username.is_empty():
		return
	
	var http := HTTPRequest.new()
	add_child(http)
	http.request_completed.connect(_on_ranked_limits_response.bind(http))
	
	var headers := ["Content-Type: application/json", Globals.get_auth_header()]
	var url := Globals.backend_ip + "/users/" + Globals.username + "/ranked-limits"
	var err := http.request(url, headers, HTTPClient.METHOD_GET)
	if err != OK:
		http.queue_free()

##Handle ranked limits response
func _on_ranked_limits_response(result: int, response_code: int, _headers: PackedStringArray, body: PackedByteArray, http: HTTPRequest) -> void:
	http.queue_free()
	
	if result != HTTPRequest.RESULT_SUCCESS or response_code != 200:
		return
	
	var json := JSON.new()
	if json.parse(body.get_string_from_utf8()) != OK:
		return
	
	var data: Dictionary = json.data
	if data.has("ranked_games_left"):
		_server_ranked_left = int(data["ranked_games_left"])
		ranked_limits_updated.emit(_server_ranked_left)
