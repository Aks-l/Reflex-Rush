extends Control

@onready var stats_container = $Panel/MarginContainer/ScrollContainer2/statscontainer
@onready var http_node := $Panel/restapi

var stats_row = load("res://menuScenes/stats/statsentry/Statsentry.tscn")
var match_row = load("res://menuScenes/stats/matchentry/matchentry.tscn")
var http = "http://localhost:8080"

##Runs a get request to get the all stats data and match history
##Starts a timer which changes loading message to an error message
func _ready() -> void:
	#Show message if not logged in
	if Globals.username.is_empty():
		$Panel/MarginContainer/statslabel.text = "Error: Please log in to view stats"
		$matchpanel/matchlabel.text = "Error: Please log in to view matches"
		return
	
	http_node.get_request(Globals.backend_ip+"/profile/"+Globals.username+"/")
	$Panel/apifailedTimer.start(5)
	
##From the received data instantiate stat entries, filling them with data.
func create_stats(data):
	if typeof(data) == TYPE_DICTIONARY:
		for key in data.keys():
			var row = stats_row.instantiate()	
			var value = data[key]
			if typeof(value) == TYPE_FLOAT:
				#whole number converted to int
				if is_equal_approx(value, round(value)):
					value = str(int(value))
				else:
					value = "%0.2f" % value
			else:
				value = str(value)
			row.set_data(key, value)
			stats_container.add_child(row)
			
##Instantiate match entries, populating its fields with received data
func create_matches(data):
	if typeof(data) == TYPE_ARRAY:
		for match_data in data:
			var row = match_row.instantiate()
			
			var display_name = match_data.get("display_name", "")
			var opponent = match_data.get("opponent_display_name", "")
			var score = match_data.get("score", "")
			var opponent_score = match_data.get("opponent_score", "")
			var result = match_data.get("result", "")
			var date = match_data.get("date", "")
			
			var enemy_result = "win"
			if result == "win":
				enemy_result = "loss"
				
			row.set_data(display_name,opponent,score,opponent_score,result,enemy_result,date)
			$matchpanel/MarginContainer/ScrollContainer/matchesVBoxContainer.add_child(row)
			
##Handled finished api request, sending its data to appropriate functions. 
func _on_restapi_request_done(data: Variant) -> void:
		if typeof(data) == TYPE_DICTIONARY:
			$Panel/MarginContainer/statslabel.visible = false
			$matchpanel/matchlabel.visible = false
			if data.has("stats"):
				create_stats(data["stats"])

			if data.has("matches"):
				create_matches(data["matches"])

func _on_generic_button_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/main_menu/mainmenu.tscn")
	
## always runs, but the text is not visible if the requested data was received  
func _on_apifailed_timer_timeout() -> void:
	$Panel/MarginContainer/statslabel.text = "Error: failed to load stats"
	$matchpanel/matchlabel.text = "Error: failed to load matches"
