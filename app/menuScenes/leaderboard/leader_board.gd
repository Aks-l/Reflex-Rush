extends Control

class PlayerEntry:
	extends RefCounted
	var name: String
	var score: float
	var country_code: String
	static func from_dict(d: Dictionary) -> PlayerEntry:
		var p: PlayerEntry = PlayerEntry.new()
		p.name = String(d.get("display_name", ""))
		p.score = float(d.get("score", 0.0))
		p.country_code = String(d.get("country_code","AD"))
		return p
# Needs to be in the order they have their content added 
@onready var leaderboard_containers := [
	$TabContainer/Global/MarginContainer/GlobalContainer,
	$TabContainer/Friends/MarginContainer/FriendsContainer
]
@onready var local: VBoxContainer = $TabContainer/Local/MarginContainer/LocalContainer
@onready var tab_container = $TabContainer
@onready var empty_state_label = $emptyboardlabel
@onready var next_button = $NextButton

var board_index := 0
var start_tab := 0
var current_tab := 0
var cursor := 0

## How many entries can be loaded at once
var limit: String = "20"
var current_mode = "singleplayer" #Default starting board
var current_period = "dailyscores"

@onready var http_node := $restapi

signal query_done
var entry_scene: PackedScene = preload("res://menuScenes/leaderboard/leaderboardentry/leader_board_entry.tscn")

const LEADBOARDFILEPATH: String = "user://leaderboard.ndjson"
const MAIN_MENU_SCENE: String = "res://menuScenes/main_menu/mainmenu.tscn"

@export var return_button_path: NodePath = NodePath("")
@onready var return_button: Button = get_node_or_null(return_button_path) as Button

##Initialize with data from file
func _ready() -> void:
	set_label("Loading leaderboard ...")
	tab_container.current_tab = start_tab
	var abs_path: String = ProjectSettings.globalize_path(LEADBOARDFILEPATH)
	print("Leaderboard file (absolute): ", abs_path)

	if return_button != null and not return_button.is_connected("pressed", Callable(self, "_on_return_pressed")):
		return_button.pressed.connect(_on_return_pressed)

	var data: Array[PlayerEntry] = load_from_file()

	clear_leaderboard()
	#Load in leaderboards from database, optional check here if user has internet connection
	load_leaderboards()
	#load in local leaderboard
	if data.size() == 0:
		set_label("no data found")
	else:
		populate_leaderboard(data,local)

##Loads in external leaderboards from the database
func load_leaderboards() -> void:
	set_label("Loading leaderboard ...")
	 # @see _on_restapi_request_done for usage of boardindex
	board_index = 0
	#set_label("Loading leaderboard ...")
	http_node.get_request(
		Globals.backend_ip+"/leaderboard/"+current_period+"/?mode="
		+current_mode+"&limit="+limit+"&cursor="+str(cursor))
	await query_done
	http_node.get_request(
	Globals.backend_ip+"/leaderboard/"+current_period+"/?mode="+current_mode+
	"&username="+Globals.username+"&limit="+limit+"&cursor="+str(cursor))
	check_for_empty_tab(start_tab)

##Populate the leaderboard UI with player data
func populate_leaderboard(players_data: Array[PlayerEntry],board: VBoxContainer) -> void:
	var i: int = 0
	var size = int(limit)
	if players_data.size() < int(limit):
		size = players_data.size()
	while i < size:
		var player: PlayerEntry = players_data[i]
		var entry: Control = entry_scene.instantiate()
		var rank_lbl: Label = entry.get_node("Rank") as Label
		var name_lbl: Label = entry.get_node("PlayerName") as Label
		var score_lbl: Label = entry.get_node("Score") as Label
		var country_lbl: Label = entry.get_node("Country/CountryLabel") as Label

		rank_lbl.text = str(cursor+i +1)
		name_lbl.text = player.name
		score_lbl.text = "%.2f" % player.score
		country_lbl.text = country_code_to_flag(player.country_code)
		if (board != null):
			board.add_child(entry)
		i += 1
		

##Load player data from file, return empty array if file missing or error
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
			if d.has("display_name") and d.has("score"):
				list.append(PlayerEntry.from_dict(d))
		list.sort_custom(func(a, b): return a["score"] > b["score"])
	return list

##Handle return to main menu
func _on_return_pressed() -> void:
	get_tree().change_scene_to_file(MAIN_MENU_SCENE)
	
##Handles a http request being completed, mainly which boards should receive the acquired data
func _on_restapi_request_done(data: Variant, _error: bool) -> void:	
	if typeof(data) != TYPE_ARRAY:
		if typeof(data) == TYPE_DICTIONARY:
			set_label("Error: "+data["error"])
			push_error("API Error for board_index ", board_index, ": ", data)
		else :
			push_error("Unexpected data format: %s" % typeof(data))
		board_index += 1
		emit_signal("query_done")
		return
	
	var entries: Array[PlayerEntry] = []
	for x in data:
		var entry = PlayerEntry.from_dict(x)
		entries.append(entry)
	populate_leaderboard(entries,leaderboard_containers[board_index])
	board_index += 1
	#lets in the next leaderboard in the que
	emit_signal("query_done")

##Clears all leaderboards of their current data
func clear_leaderboard():
	for board in leaderboard_containers:
		for child in board.get_children():
			board.remove_child(child)  # Remove immediately from scene tree
			child.queue_free()  # Then schedule for deletion
			
## converts a string into unicode
func country_code_to_flag(code: String) -> String:
	code = code.to_upper()
	var flag := ""
	
	for i in code:
		var letter_codepoint := i.unicode_at(0)
		var base := 0x1F1E6
		var offset := letter_codepoint - "A".unicode_at(0)
		flag += String.chr(base + offset)
	
	return flag



##Handles a new mode being selected and reload the board
func _on_option_button_item_selected(index: int) -> void:
	match index:
		0:  current_mode = "singleplayer"
		1:  current_mode = "multiplayer"
		2:  current_mode = "custom"
	clear_leaderboard()
	load_leaderboards()

##Handles a new mode being selected and reload the board
func _on_period_option_button_item_selected(index: int) -> void:
	match index:
		0:  current_period = "dailyscores"
		1:  current_period = "monthlyscores"
		2:  current_period = "yearlyscores"
	clear_leaderboard()
	load_leaderboards()

##Occurs if user switches tabs
func _on_tab_container_tab_changed(tab: int) -> void:
	current_tab = tab
	if cursor != 0:
		cursor = 0
		$BackButton.visible = false
		clear_leaderboard()
		load_leaderboards()
	check_for_empty_tab(current_tab)

##Checks if the given tab contains any data, and makes an error message visible if it is
##@param tab: the index of the tab 0,1,2 ...
func check_for_empty_tab(tab: int) -> void:
	var current_tab_objects = tab_container.get_child(tab)
	# 0 becasue its the scrollcontainers first and only child
	var marginContainer = current_tab_objects.get_child(0)
	var vbox = marginContainer.get_child(0)
	var child_count = vbox.get_child_count()
	# Works becasue "visible" is a bool
	empty_state_label.visible = child_count == 0
	if current_tab == tab:
		if child_count >= int(limit):
			next_button.visible = true
		else:
			next_button.visible = false
	# special case for local tab, to never have visible buttons
	if tab == 2:
		next_button.visible = false
		$BackButton.visible = false
##Sets the received text as the "error" labels text and checks if it should be visible or not
func set_label(text: String):
	empty_state_label.text = text
	check_for_empty_tab(current_tab)
	
func _on_next_button_pressed() -> void:
	$BackButton.visible = true
	cursor += int(limit);
	clear_leaderboard()
	load_leaderboards()
	
func _on_back_button_pressed() -> void:
	cursor -= int(limit);
	clear_leaderboard()
	load_leaderboards()
	if cursor <= 0:
		$BackButton.visible = false
