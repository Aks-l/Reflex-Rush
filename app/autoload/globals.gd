extends Node

# API Configuration
const backend_ip = "http://10.212.175.80/v1"
const ws_ip = "ws://10.212.175.80/v1/ws/match"

# Authentication data
var session_token: String = ""
var refresh_token: String = ""
var username: String = ""
var is_admin: bool = false
var session_expires_at: int = 0
var refresh_expires_at: int = 0

# Refresh state
var _is_refreshing: bool = false
var _refresh_callbacks: Array[Callable] = []

##Check if user is authenticated
func is_authenticated() -> bool:
	return not session_token.is_empty() and session_expires_at > Time.get_unix_time_from_system()

##Check if session needs refresh
func needs_refresh() -> bool:
	if refresh_token.is_empty():
		return false
	var current_time = Time.get_unix_time_from_system()
	var time_until_expiry = session_expires_at - current_time
	return time_until_expiry < 300 and refresh_expires_at > current_time

##Get authentication header for API requests
func get_auth_header() -> String:
	if is_authenticated():
		return "Authorization: Bearer " + session_token
	return ""

##Refresh session using refresh token
func refresh_session(callback: Callable = Callable()) -> void:
	if refresh_token.is_empty():
		print("No refresh token available")
		if callback.is_valid():
			callback.call(false)
		return
	
	# If already refreshing, queue the callback
	if _is_refreshing:
		if callback.is_valid():
			_refresh_callbacks.append(callback)
		return
	
	_is_refreshing = true
	if callback.is_valid():
		_refresh_callbacks.append(callback)
	
	var http = HTTPRequest.new()
	add_child(http)
	http.request_completed.connect(_on_refresh_completed)
	
	var body = JSON.stringify({"refreshToken": refresh_token})
	var headers = [
		"Content-Type: application/json"
	]
	
	var error = http.request(backend_ip + "/auth/refresh", headers, HTTPClient.METHOD_POST, body)
	if error != OK:
		print("Failed to send refresh request")
		http.queue_free()
		_is_refreshing = false
		_notify_refresh_callbacks(false)
##Handle refresh response
func _on_refresh_completed(result: int, response_code: int, headers: PackedStringArray, body: PackedByteArray) -> void:
	var http = get_node("HTTPRequest")
	if http:
		http.queue_free()
	
	_is_refreshing = false
	
	if response_code == 200:
		var json = JSON.parse_string(body.get_string_from_utf8())
		if json and json.has("sessionToken"):
			session_token = json.get("sessionToken", "")
			refresh_token = json.get("refreshToken", refresh_token)
			session_expires_at = json.get("sessionExpiresAt", 0)
			refresh_expires_at = json.get("refreshExpiresAt", 0)
			print("Session refreshed successfully")
			_notify_refresh_callbacks(true)
		else:
			print("Invalid refresh response")
			_notify_refresh_callbacks(false)
	else:
		print("Session refresh failed: ", response_code)
		# Clear tokens on refresh failure
		session_token = ""
		refresh_token = ""
		username = ""
		is_admin = false
		session_expires_at = 0
		refresh_expires_at = 0
		_notify_refresh_callbacks(false)

##Notify all queued callbacks about refresh result
func _notify_refresh_callbacks(success: bool) -> void:
	for callback in _refresh_callbacks:
		if callback.is_valid():
			callback.call(success)
	_refresh_callbacks.clear()

##Clear all authentication data and logout user
func clear_auth() -> void:
	session_token = ""
	refresh_token = ""
	username = ""
	is_admin = false
	session_expires_at = 0
	refresh_expires_at = 0
	_refresh_callbacks.clear()
