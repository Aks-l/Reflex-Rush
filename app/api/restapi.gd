extends Node

@onready var http := $HTTPRequest

signal request_done(data)

##Build headers for requests, with auth if logged in
func _build_headers(additional_headers: Array = []) -> Array:
	var headers = []
	
	if Globals.is_authenticated():
		headers.append("Authorization: Bearer " + Globals.session_token)
	
	for header in additional_headers:
		headers.append(header)
	
	return headers

##Make GET request to URL
func get_request(url: String) -> void:
	var headers = _build_headers()
	var err = http.request(url, headers)
	if err != OK:
		push_error("Failed to send request: %s" % err)
		
##Make request with JSON payload
func payload_request(url: String, data: Dictionary, method: HTTPClient.Method) -> void:
	var headers = _build_headers(["Content-Type: application/json"])
	var body = JSON.stringify(data)
	var err = http.request(url, headers, method, body)
	if err != OK:
		push_error("Request with payload failed: %s" % err)

##Handle completed HTTP requests		
func _on_http_request_request_completed(result: int, _response_code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	if result != HTTPRequest.RESULT_SUCCESS:
		push_error("Request failed with result: %s" % result)
		return
	var body_text = body.get_string_from_utf8()
	var json = JSON.parse_string(body_text)
	
	if json == null:
		push_error("Failed to parse JSON: %s" % body_text)
	else:
		emit_signal("request_done", json)
