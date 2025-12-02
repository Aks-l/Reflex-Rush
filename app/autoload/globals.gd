extends Node

# API Configuration
const backend_ip = "http://10.212.175.80/v1"
const ws_ip = "ws://10.212.175.80/v1/ws/match"
const AUTH_SAVE_PATH = "user://auth.cfg"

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

func _ready() -> void:
	load_auth()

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
		return "Authorization: " + session_token
	return ""

##Save authentication data to disk
func save_auth() -> void:
	var config = ConfigFile.new()
	config.set_value("auth", "session_token", session_token)
	config.set_value("auth", "refresh_token", refresh_token)
	config.set_value("auth", "username", username)
	config.set_value("auth", "is_admin", is_admin)
	config.set_value("auth", "session_expires_at", session_expires_at)
	config.set_value("auth", "refresh_expires_at", refresh_expires_at)
	var err = config.save(AUTH_SAVE_PATH)
	if err != OK:
		push_warning("Failed to save auth data: %d" % err)

##Load authentication data from disk
func load_auth() -> void:
	var config = ConfigFile.new()
	var err = config.load(AUTH_SAVE_PATH)
	if err != OK:
		return 
	
	session_token = config.get_value("auth", "session_token", "")
	refresh_token = config.get_value("auth", "refresh_token", "")
	username = config.get_value("auth", "username", "")
	is_admin = config.get_value("auth", "is_admin", false)
	session_expires_at = config.get_value("auth", "session_expires_at", 0)
	refresh_expires_at = config.get_value("auth", "refresh_expires_at", 0)
	
	#Use refresh token if session expired
	if not is_authenticated() and needs_refresh():
		refresh_session()
	elif not is_authenticated():
		#If both are timed out, require fresh login
		clear_auth()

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
	http.name = "RefreshHTTPRequest"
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
	var http = get_node_or_null("RefreshHTTPRequest")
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
			save_auth()
			print("Session refreshed successfully")
			_notify_refresh_callbacks(true)
		else:
			print("Invalid refresh response")
			_notify_refresh_callbacks(false)
	else:
		print("Session refresh failed: ", response_code)
		# Clear tokens on refresh failure
		clear_auth()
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
	if FileAccess.file_exists(AUTH_SAVE_PATH):
		DirAccess.remove_absolute(AUTH_SAVE_PATH)
