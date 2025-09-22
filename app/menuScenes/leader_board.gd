extends Control

@onready var container = $ScrollContainer/VBoxContainer
var entry_scene = preload("res://menuScenes/leader_board_entry.tscn")

# Example player data
var players = [
	{"name": "Alice Rock", "score": 1},
	{"name": "Bob Builder The long named", "score": 2}, 
	{"name": "BoB Rock", "score": 5},
	{"name": "BoB Rock", "score": 12},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 6},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 50},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 60},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 150},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	{"name": "BoB Rock", "score": 1},
	
]
func _ready():

	populate_leaderboard(players)
	

func populate_leaderboard(players_data: Array) -> void:
	
	for i in range(players_data.size()):
		var player = players_data[i]
		var entry = entry_scene.instantiate()
		entry.get_node("Rank").text = str(i + 1)
		entry.get_node("PlayerName").text = player.name
		entry.get_node("Score").text = str(player.score)
		# TODO sett land også
		container.add_child(entry)


func _on_return_pressed() -> void:
	get_tree().change_scene_to_file("res://mainMenu/mainmenu.tscn")
