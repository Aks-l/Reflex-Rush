extends Control

@onready var container = $ScrollContainer/VBoxContainer
var entry_scene = preload("res://menuScenes/leader_board_entry.tscn")
# path to file local leaderboard is stored and written to for now
const LEADBOARDFILEPATH = "res://reflex_leader_board.dat"	

# Example player data hardcoded for now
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
	#Just for debuging
	save_to_file(players)
	var q = load_from_file()
	print(q)
	populate_leaderboard(players)
	

func populate_leaderboard(players_data: Array) -> void:
	for i in range(players_data.size()):
		var player = players_data[i]
		var entry = entry_scene.instantiate()
		entry.get_node("Rank").text = str(i + 1)
		entry.get_node("PlayerName").text = player.name
		entry.get_node("Score").text = str(player.score)
		entry.get_node("Country/CountryLabel").text = "North Korea"  #hardcoded for now
		entry.get_node("Country/CountryIcon").texture = load("res://moles/moleBLUE.png") # hardcoded for now

		container.add_child(entry)


func _on_return_pressed() -> void:
	get_tree().change_scene_to_file("res://mainMenu/mainmenu.tscn")
	
# Saves a leadboard
func save_to_file(data:Array) -> void:
	var file = FileAccess.open(LEADBOARDFILEPATH,FileAccess.WRITE)
	if file:
		file.store_line(JSON.stringify(data))
		file.close()
		
func load_from_file() -> Array:
	var file = FileAccess.open(LEADBOARDFILEPATH,FileAccess.READ)
	if file:
		var string = file.get_as_text()
		var content = str_to_var(string)
		return content
	else:
		return []
