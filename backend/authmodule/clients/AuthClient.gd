# AuthClient.gd Godot 4.5
# Should be placed in res://scripts/AuthClient.gd

extends Node

# Configuration
var base_url: String = "http://localhost:8080/auth"
var login_endpoint: String = base_url + "/login"
var refresh_endpoint: String = base_url + "/refresh"
var logout_endpoint: String = base_url + "/logout"
var token_storage_path: String = "user://auth_tokens.save"

# Token storage
var session_token: String = ""
var refresh_token: String = ""
var session_expires_at: int = 0
var refresh_expires_at: int = 0

# Error codes, need to match Go error strings exactly
const ERR_INVALID_CREDENTIALS = "invalid username or password"
const ERR_INVALID_BODY = "invalid request body"
const ERR_SESSION_EXPIRED = "session token expired"
const ERR_REFRESH_TOKEN_EXPIRED = "refresh token expired"
const ERR_INVALID_REFRESH = "invalid refresh token"
const ERR_NO_TOKEN = "no session token provided"

# Prevent multiple simultaneous refresh calls
var refreshing: bool = false

func _ready() -> void:
	# Load tokens from saved data
	load_tokens()

# Save tokens to device storage
func save_tokens() -> void:
	var save_data: Dictionary = {
		"session_token": session_token,
		"refresh_token": refresh_token,
		"session_expires_at": session_expires_at,
		"refresh_expires_at": refresh_expires_at
	}
	var file: FileAccess = FileAccess.open(token_storage_path, FileAccess.WRITE)
	file.store_string(JSON.stringify(save_data))
	file.close()

# Load tokens from device storage
func load_tokens() -> void:
	if not FileAccess.file_exists(token_storage_path):
		return
	
	var file: FileAccess = FileAccess.open(token_storage_path, FileAccess.READ)
	var json_string: String = file.get_as_text()
	file.close()
	
	var json: JSON = JSON.new()
	var parse_result: int = json.parse(json_string)
	if parse_result == OK:
		var data: Dictionary = json.data
		session_token = data.get("session_token", "")
		refresh_token = data.get("refresh_token", "")
		session_expires_at = data.get("session_expires_at", 0)
		refresh_expires_at = data.get("refresh_expires_at", 0)

# Clear all tokens
func clear_tokens() -> void:
	session_token = ""
	refresh_token = ""
	session_expires_at = 0
	refresh_expires_at = 0
	if FileAccess.file_exists(token_storage_path):
		DirAccess.remove_absolute(token_storage_path)

# Check if session is expired or about to expire
func is_session_expired() -> bool:
	if session_token == "":
		return true
	var current_time: float = Time.get_unix_time_from_system()
	return current_time > session_expires_at - 60  # Refresh 1 minute before expiry

# Check if refresh token is expired
func is_refresh_token_expired() -> bool:
	if refresh_token == "":
		return true
	var current_time: float = Time.get_unix_time_from_system()
	return current_time > refresh_expires_at

# Login with username and password
func login(username: String, password: String) -> Dictionary:
	var http_request: HTTPRequest = HTTPRequest.new()
	add_child(http_request)
	
	var body: String = JSON.stringify({"username": username, "password": password})
	var headers: PackedStringArray = ["Content-Type: application/json"]
	
	http_request.request(login_endpoint, headers, HTTPClient.METHOD_POST, body)
	var result: Array = await http_request.request_completed
	http_request.queue_free()
	
	var response_code: int = result[1]
	var response_body: String = result[3].get_string_from_utf8()
	
	if response_code != 200:
		var error_data: Variant = JSON.parse_string(response_body)
		return {"error": error_data.get("error", "Login failed")}
	
	var data: Variant = JSON.parse_string(response_body)
	session_token = data.get("sessionToken", "")
	refresh_token = data.get("refreshToken", "")
	session_expires_at = data.get("sessionExpiresAt", 0)
	refresh_expires_at = data.get("refreshExpiresAt", 0)
	
	save_tokens()
	return {"success": true, "username": data.get("username", "")}

# Refresh session token
func refresh_session() -> Dictionary:
	if refreshing:
		await get_tree().create_timer(0.5).timeout
		return await refresh_session()
	
	if is_refresh_token_expired():
		clear_tokens()
		return {"error": ERR_REFRESH_TOKEN_EXPIRED}
	
	refreshing = true
	
	var http_request: HTTPRequest = HTTPRequest.new()
	add_child(http_request)
	
	var body: String = JSON.stringify({"refreshToken": refresh_token})
	var headers: PackedStringArray = ["Content-Type: application/json"]
	
	http_request.request(refresh_endpoint, headers, HTTPClient.METHOD_POST, body)
	var result: Array = await http_request.request_completed
	http_request.queue_free()
	
	refreshing = false
	
	var response_code: int = result[1]
	var response_body: String = result[3].get_string_from_utf8()
	
	if response_code != 200:
		var error_data: Variant = JSON.parse_string(response_body)
		var error_msg: String = error_data.get("error", "Refresh failed")
		# Clear tokens if refresh token is invalid/expired
		if error_msg == ERR_REFRESH_TOKEN_EXPIRED or error_msg == ERR_INVALID_REFRESH:
			clear_tokens()
		return {"error": error_msg}
	
	var data: Variant = JSON.parse_string(response_body)
	session_token = data.get("sessionToken", "")
	session_expires_at = data.get("sessionExpiresAt", 0)
	# Store new refresh token (token rotation)
	refresh_token = data.get("refreshToken", "")
	refresh_expires_at = data.get("refreshExpiresAt", 0)
	
	save_tokens()
	return {"success": true}

# Make authenticated request with automatic token refresh
func fetch(url: String, method: HTTPClient.Method = HTTPClient.METHOD_GET, body: String = "") -> Array:
	# Check if session needs refresh
	if is_session_expired():
		if is_refresh_token_expired():
			clear_tokens()
			return [null, {"error": ERR_REFRESH_TOKEN_EXPIRED}]
		
		var refresh_result: Dictionary = await refresh_session()
		if refresh_result.has("error"):
			return [null, refresh_result]
	
	# Make the actual request
	var http_request: HTTPRequest = HTTPRequest.new()
	add_child(http_request)
	
	var headers: PackedStringArray = [
		"Content-Type: application/json",
		"Authorization: " + session_token
	]
	
	http_request.request(url, headers, method, body)
	var result: Array = await http_request.request_completed
	http_request.queue_free()
	
	var response_code: int = result[1]
	var response_body: String = result[3].get_string_from_utf8()
	
	# Handle session expired during request
	if response_code == 401:
		var error_data: Variant = JSON.parse_string(response_body)
		var error_msg: String = error_data.get("error", "")
		
		if error_msg == ERR_SESSION_EXPIRED:
			# Try to refresh and retry
			var refresh_result: Dictionary = await refresh_session()
			if refresh_result.has("error"):
				return [null, refresh_result]
			# Retry the request
			return await fetch(url, method, body)
		
		if error_msg == ERR_REFRESH_TOKEN_EXPIRED or error_msg == ERR_INVALID_REFRESH:
			clear_tokens()
			return [null, {"error": ERR_REFRESH_TOKEN_EXPIRED}]
	
	# Parse and return response
	var data: Variant = JSON.parse_string(response_body) if response_body else null
	return [data, null]

# Logout
func logout() -> void:
	if session_token != "":
		var http_request: HTTPRequest = HTTPRequest.new()
		add_child(http_request)
		
		var body: String = JSON.stringify({"refreshToken": refresh_token})
		var headers: PackedStringArray = [
			"Content-Type: application/json",
			"Authorization: " + session_token
		]
		
		http_request.request(logout_endpoint, headers, HTTPClient.METHOD_POST, body)
		await http_request.request_completed
		http_request.queue_free()
	
	clear_tokens()
