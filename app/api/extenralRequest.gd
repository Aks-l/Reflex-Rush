extends Node
	
signal request_done(data)


func _ready():
	$HTTPRequest.request_completed.connect(_on_http_request_request_completed)

func _fetch(url: String) -> void:
	$HTTPRequest.request(url)
	var err = $HTTPRequest.request(url)
	if err != OK:
		print("request error",err)

func _on_http_request_request_completed(result, response_code, headers, body):
	var json = JSON.parse_string(body.get_string_from_utf8())
	if (json != null): 
		emit_signal("request_done", json)
	else:
		print("Parse failed")
