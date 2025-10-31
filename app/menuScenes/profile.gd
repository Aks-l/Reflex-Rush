extends Control

@onready var stats_container = $MarginContainer/statscontainer
@onready var http_node := $restapi

var stats_row = load("res://menuScenes/Statsentry.tscn")
var match_row = load("res://menuScenes/matchentry.tscn")
var url = "http://localhost:8080/"
var username = "alice"
var string = '{"games played":4,"top score":180.6,"average score":156.275001525879,"top multiplayer score":160.5,"top singleplayer score":180.6,"top custom score":123.5,"total wins":0,"total losses":0}'

func _ready() -> void:
	http_node.get_request(url+"/profile/"+username+"/")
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
func create_matches(data):
	if typeof(data) == TYPE_ARRAY:
		for match_data in data:
			var row = match_row.instantiate()
			
			var username = match_data.get("username", "")
			var opponent = match_data.get("opponent_username", "")
			var score = match_data.get("score", "")
			var opponent_score = match_data.get("opponent_score", "")
			var result = match_data.get("result", "")
			var date = match_data.get("date", "")
			
			var enemy_result = "win"
			if result == "win":
				enemy_result = "loss"
				
			row.set_data(username,opponent,score,opponent_score,result,enemy_result,date)
			$ScrollContainer/VBoxContainer.add_child(row)
			
		
	

func _on_restapi_request_done(data: Variant) -> void:
		if typeof(data) == TYPE_DICTIONARY:
			if data.has("stats"):
				create_stats(data["stats"])

			if data.has("matches"):
				create_matches(data["matches"])


func _on_generic_button_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/main_menu/mainmenu.tscn")
