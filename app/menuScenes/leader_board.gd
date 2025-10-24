extends Control



class PlayerEntry:
	extends RefCounted
	var name: String
	var score: float

	static func from_dict(d: Dictionary) -> PlayerEntry:
		var p: PlayerEntry = PlayerEntry.new()
		p.name = String(d.get("username", "guest"))
		p.score = float(d.get("score", 0.0))
		return p
# Needs to be in the order they have their content added 
@onready var leaderboard_containers := [
	$TabContainer/Global/GlobalContainer,
	$TabContainer/Friends/FriendsContainer
]
@onready var local: VBoxContainer = $TabContainer/Local/LocalContainer

var board_index := 0

#TODO: hardcoded for now
var username = "alice"
var limit = "10"
var current_mode = "multiplayer"
var current_period = "monthlyscores"

@onready var http_node := $restapi

signal query_done
var entry_scene: PackedScene = preload("res://menuScenes/leader_board_entry.tscn")

const LEADBOARDFILEPATH: String = "user://leaderboard.ndjson"
const MAIN_MENU_SCENE: String = "res://menuScenes/main_menu/mainmenu.tscn"

@export var return_button_path: NodePath = NodePath("")
@onready var return_button: Button = get_node_or_null(return_button_path) as Button

## Initialize with data from file
func _ready() -> void:
	var abs_path: String = ProjectSettings.globalize_path(LEADBOARDFILEPATH)
	print("Leaderboard file (absolute): ", abs_path)

	if return_button != null and not return_button.is_connected("pressed", Callable(self, "_on_return_pressed")):
		return_button.pressed.connect(_on_return_pressed)

	var data: Array[PlayerEntry] = load_from_file()
	#Load in leaderboards from database, optional check here if user has internet connection
	load_leaderboards()
	#load in local leaderboard
	populate_leaderboard(data,local)
	
func load_leaderboards() -> void:
	 # @see _on_restapi_request_done for usage of boardindex
	board_index = 0
	http_node.get_request("http://localhost:8080/leaderboard/"+current_period+"/?mode="+current_mode)
	#TODO: hardcoded mode and table in request
	await query_done
	http_node.get_request("http://localhost:8080/leaderboard/friends/?username="+username+"&"+limit)
	#TODO: hardcoded username in request

## Populate the leaderboard UI with player data
func populate_leaderboard(players_data: Array[PlayerEntry],board: VBoxContainer) -> void:
	var i: int = 0
	while i < players_data.size():
		var player: PlayerEntry = players_data[i]
		var entry: Control = entry_scene.instantiate()
		var rank_lbl: Label = entry.get_node("Rank") as Label
		var name_lbl: Label = entry.get_node("PlayerName") as Label
		var score_lbl: Label = entry.get_node("Score") as Label
		var country_lbl: Label = entry.get_node("Country/CountryLabel") as Label
		var country_icon: TextureRect = entry.get_node("Country/CountryIcon") as TextureRect

		rank_lbl.text = str(i + 1)
		name_lbl.text = player.name
		score_lbl.text = "%.2f" % player.score
		country_lbl.text = "Norway"	# hardcoded for now
		country_icon.texture = load("res://moles/moleBLUE.png") as Texture2D	# hardcoded for now
		if (board != null):
			board.add_child(entry)
		i += 1

## Load player data from file, return empty array if file missing or error
func load_from_file() -> Array[PlayerEntry]:
	var list: Array[PlayerEntry] = []
	if not FileAccess.file_exists(LEADBOARDFILEPATH):
		return list

	var f: FileAccess = FileAccess.open(LEADBOARDFILEPATH, FileAccess.READ)
	if f == null:
		return list

	while not f.eof_reached():
		var line: String = f.get_line()
		if line.strip_edges().is_empty():
			continue
		var parsed: Variant = JSON.parse_string(line)
		if parsed is Dictionary:
			var d: Dictionary = parsed as Dictionary
			if d.has("name") and d.has("score"):
				list.append(PlayerEntry.from_dict(d))
		list.sort_custom(func(a, b): return a["score"] > b["score"])
	return list

## Handle return to main menu
func _on_return_pressed() -> void:
	get_tree().change_scene_to_file(MAIN_MENU_SCENE)

func _on_restapi_request_done(data: Variant) -> void:	
	if typeof(data) != TYPE_ARRAY:
		push_error("Unexpected data format: $s" % typeof(data))
		return
	var entries: Array[PlayerEntry] = []
	for x in data:
		var entry = PlayerEntry.from_dict(x)
		entries.append(entry)
	populate_leaderboard(entries,leaderboard_containers[board_index])
	board_index += 1
	emit_signal("query_done")

func clear_leaderboard():
	for board in leaderboard_containers:
		for child in board.get_children():
			child.queue_free()

func _on_option_button_item_selected(index: int) -> void:
	match index:
		0:  current_mode = "singleplayer"
		1:  current_mode = "multiplayer"
		2:  current_mode = "custom"
	clear_leaderboard()
	load_leaderboards()


func _on_period_option_button_item_selected(index: int) -> void:
	match index:
		0:  current_period = "dailyscores"
		1:  current_period = "monthlyscores"
		2:  current_period = "yearlyscores"
	clear_leaderboard()
	load_leaderboards()
