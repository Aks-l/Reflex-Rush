extends Node

@onready var http := $HTTPRequest
# paramters: a json body and a bool indicating if there where any errors
signal request_done(data)

func get_request(url: String) -> void:
	var err = http.request(url)
	if err != OK:
		push_error("Failed to send request: %s" % err)
		
func payload_request (url: String,data: Dictionary, method: HTTPClient.Method) -> void:
	var headers = ["Content-Type: application/json"]
	var body = JSON.stringify(data)
	var err = http.request(url, headers, method, body)
	if err != OK:
		push_error("Request with payload failed: %s" % err)

## Occurs when a http request completes or timeouts
## always emits a request_done singal with some data and a bool indicating wheter an error occured or not
func _on_http_request_request_completed(result: int, response_code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	if result != HTTPRequest.RESULT_SUCCESS:
		match result:
			HTTPRequest.RESULT_TIMEOUT:
				emit_signal("request_done",{"status": " Internal server error"},true)
			_:
				emit_signal("request_done",{"status": " Unresolved error"},true)
				push_error()
		push_error("Request failed with result: %s" % result)

	else:

		var body_text = body.get_string_from_utf8()

		var json = JSON.parse_string(body_text)
		match response_code:
			# response code OK
			200: 
				if json == null:
					push_error("Failed to parse JSON: %s" % body_text)
					emit_signal("request_done",{"status": " Internal server error"},true)			
				else:
					emit_signal("request_done", json,false)
			# Everything else handles as "error" 
			_: 
				if json == null:
					push_error("Failed to parse JSON: %s" % body_text)
					emit_signal("request_done",{"error": " Internal server error"},true)	
				else:
					emit_signal("request_done", json,true)
