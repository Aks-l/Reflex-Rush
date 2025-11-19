extends Node

# API Configuration
const backend_ip = "http://10.212.175.80"
const ws_ip = "ws://10.212.175.80/ws/match"

# Authentication data
var session_token: String = ""
var refresh_token: String = ""
var username: String = ""
var is_admin: bool = false

# Check if user is authenticated
func is_authenticated() -> bool:
	return not session_token.is_empty()

# Get authentication header for API requests
func get_auth_header() -> String:
	if is_authenticated():
		return "Authorization: Bearer " + session_token
	return ""

# Refresh the session token using refresh token
func refresh_session() -> void:
	if refresh_token.is_empty():
		print("No refresh token available")
		return
	
	var http = HTTPRequest.new()
	add_child(http)
	http.request_completed.connect(_on_refresh_completed)
	
	var headers = [
		"Content-Type: application/json",
		"Authorization: Bearer " + refresh_token
	]
	
	var error = http.request(backend_ip + "/auth/refresh", headers, HTTPClient.METHOD_POST, "")
	if error != OK:
		print("Failed to send refresh request")
		http.queue_free()

func _on_refresh_completed(result: int, response_code: int, headers: PackedStringArray, body: PackedByteArray) -> void:
	var http = get_node("HTTPRequest")
	if http:
		http.queue_free()
	
	if response_code == 200:
		var json = JSON.parse_string(body.get_string_from_utf8())
		if json and json.has("sessionToken"):
			session_token = json.get("sessionToken", "")
			print("Session refreshed successfully")
		else:
			print("Invalid refresh response")
	else:
		print("Session refresh failed: ", response_code)
		# Clear tokens on refresh failure
		session_token = ""
		refresh_token = ""
		username = ""
		is_admin = false

# Clear all authentication data (logout)
func clear_auth() -> void:
	session_token = ""
	refresh_token = ""
	username = ""
	is_admin = false
