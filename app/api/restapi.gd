extends Node

@onready var http := $HTTPRequest
# paramters: a json body and a bool indicating if there where any errors
signal request_done(data, has_error: bool)
signal request_error(error_message: String, status_code: int)

# Retry state for 401 handling
var _pending_request: Dictionary = {}

##Build headers for requests, with auth if logged in
func _build_headers(additional_headers: Array = []) -> Array:
	var headers = []
	
	if Globals.is_authenticated():
		var auth_header = "Authorization: Bearer " + Globals.session_token
		headers.append(auth_header)
	
	for header in additional_headers:
		headers.append(header)
	
	return headers

##Make GET request to URL
func get_request(url: String) -> void:
	if Globals.needs_refresh():
		Globals.refresh_session()
	
	_pending_request = {"url": url, "method": HTTPClient.METHOD_GET, "data": {}}
	
	var headers = _build_headers()
	var err = http.request(url, headers)
	if err != OK:
		push_error("Failed to send request: %s" % err)
		_pending_request.clear()
		
##Make request with JSON payload
func payload_request(url: String, data: Dictionary, method: HTTPClient.Method) -> void:
	if Globals.needs_refresh():
		Globals.refresh_session()
	
	_pending_request = {"url": url, "method": method, "data": data}
	
	var headers = _build_headers(["Content-Type: application/json"])
	var body = JSON.stringify(data)
	var err = http.request(url, headers, method, body)
	if err != OK:
		push_error("Request with payload failed: %s" % err)
		_pending_request.clear()

##Make unauthenticated request with JSON payload
func unauth_request(url: String, data: Dictionary, method: HTTPClient.Method) -> void:
	_pending_request.clear()
	
	var headers = ["Content-Type: application/json"]
	var body = JSON.stringify(data)
	var err = http.request(url, headers, method, body)
	if err != OK:
		push_error("Unauthenticated request failed: %s" % err)

##Handle completed HTTP requests		

## Occurs when a http request completes or timeouts
## always emits a request_done singal with some data and a bool indicating wheter an error occured or not
func _on_http_request_request_completed(result: int, response_code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	if result != HTTPRequest.RESULT_SUCCESS:
		match result:
			HTTPRequest.RESULT_TIMEOUT:
				emit_signal("request_done",{"error": " Internal server error"},true)
			_:
				emit_signal("request_done",{"error": " Unresolved error"},true)
				push_error()
		push_error("Request failed with result: %s" % result)
		emit_signal("request_error", "Request failed", 0)
		return
	
	#Retry on 401 Unauthorized
	if response_code == 401 and not _pending_request.is_empty():
		print("Received 401, attempting refresh")
		if Globals.is_authenticated() and not Globals.refresh_token.is_empty():
			Globals.refresh_session(_on_refresh_for_retry)
			return
		else:
			print("Cannot retry, no refresh token available")
			emit_signal("request_error", "Authentication expired", 401)
			emit_signal("request_done", {"error": "Authentication expired"}, true)
			_pending_request.clear()
			return
	
	var body_text = body.get_string_from_utf8()
	var json = JSON.parse_string(body_text)
	
	if json == null:
		push_error("Failed to parse JSON: %s" % body_text)
		emit_signal("request_error", "Invalid JSON response", response_code)
		emit_signal("request_done", {"error": "Internal server error"}, true)
	else:
		if response_code >= 400:
			var error_msg = json.get("error", "Request failed")
			emit_signal("request_error", error_msg, response_code)
			emit_signal("request_done", json, true)
		else:
			emit_signal("request_done", json, false)
	
	_pending_request.clear()

##Called after refresh completes to retry the failed request
func _on_refresh_for_retry(success: bool) -> void:
	if not success:
		print("Refresh failed, cannot retry request")
		emit_signal("request_error", "Session refresh failed", 401)
		_pending_request.clear()
		return
	
	print("Refresh successful, retrying request...")
	#Retry with stored request details
	var url = _pending_request.get("url", "")
	var method = _pending_request.get("method", HTTPClient.METHOD_GET)
	var data = _pending_request.get("data", {})
	
	_pending_request.clear()
	
	if data.is_empty():
		get_request(url)
	else:
		payload_request(url, data, method)
