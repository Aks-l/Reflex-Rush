extends Control

@onready var stats_container = $Panel/MarginContainer/ScrollContainer2/statscontainer
@onready var match_container = $matchpanel/MarginContainer/ScrollContainer/matchesVBoxContainer

@onready var stats_label = $Panel/MarginContainer/statslabel
@onready var match_label = $matchpanel/matchlabel

@onready var http_node := $Panel/restapi
@onready var friend_button := $%FriendsOptions

var stats_row = load("res://scenes/menu/stats/statsentry/Statsentry.tscn")
var match_row = load("res://scenes/menu/stats/matchentry/matchentry.tscn")
var friends_display_name = []
var friends_user_name = []
enum REQUEST_TYPE {FRIENDS,STATS} 
var current_request = REQUEST_TYPE.FRIENDS

signal query_done

##Runs a get request to get the all stats data and match history
##Starts a timer which changes loading message to an error message
func _ready() -> void:
	#Show message if not logged in
	if Globals.username.is_empty():
		$Panel/MarginContainer/statslabel.text = "Error: Please log in to view stats"
		$matchpanel/matchlabel.text = "Error: Please log in to view matches"
		return
	
	current_request = REQUEST_TYPE.FRIENDS
	http_node.get_request(Globals.backend_ip+"/profile/"+Globals.username+"/friends")
	await query_done
	current_request = REQUEST_TYPE.STATS
	populate_options()
	http_node.get_request(Globals.backend_ip+"/profile/"+Globals.username+"/")
	

##From the received data instantiate stat entries, filling them with data.
func create_stats(data):
		#clearing out any data in the container
	for child in stats_container.get_children():
		child.queue_free()
		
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
	#clearing out any data in the container
	for child in match_container.get_children():
		child.queue_free()
		
	if typeof(data) == TYPE_ARRAY:
		for match_data in data:
			var row = match_row.instantiate()
			
			var display_name = match_data.get("display_name", "")
			var opponent = match_data.get("opponent_display_name", "")
			var gamemode = match_data.get("game_mode","")
			var result = match_data.get("result", "")
			var date = match_data.get("date", "")
			
			var enemy_result
			if result == "WIN":
				enemy_result = "loss"
				result = "win"
			elif result == "LOSS":
				result = "loss"
				enemy_result = "win"
			else:
				result = "Undecided"
				enemy_result = result
			row.set_data(display_name,opponent,result,enemy_result,gamemode,date)
			match_container.add_child(row)
			
##Handled finished api request, sending its data to appropriate functions. 
func _on_restapi_request_done(data: Variant, error: bool) -> void:

	if typeof(data) == TYPE_DICTIONARY && error == false:
		if data.has("friends"):
			for friends in data["friends"]:
				friends_display_name.push_front(friends["display_name"])
				friends_user_name.push_front(friends["username"])
			emit_signal("query_done")
		else:
			clear_container(stats_container)
			clear_container(match_container)
			if data.has("stats"):
				if data["stats"] == null:
					set_labels(stats_label,"Error: found no stats to display" )
				else:
					stats_label.visible = false
					create_stats(data["stats"])
			if data.has("matches"):
				var matches = data["matches"]
				if matches == null or matches.size() == 0:
					set_labels(match_label,"Error: found no matches to display" )
				else:
					match_label.visible = false
					create_matches(matches)
			
	else:
		
		if current_request == REQUEST_TYPE.FRIENDS:
			emit_signal("query_done")
		elif current_request == REQUEST_TYPE.STATS:
			if data != null:
				set_labels(stats_label,"Error: "+data["error"])
				set_labels(match_label,"Error: "+data["error"])
			
	
func populate_options():
	#the user themself are in their own "friendlist" so their name can be picked
	friends_user_name.push_front(Globals.username)
	friends_display_name.push_front(Globals.username)
	for friend in friends_display_name:
		friend_button.add_item(friend)
		
func set_labels(label,text: String):
	label.text = text
	label.visible = true
#
func clear_container(container):
		for child in container.get_children():
			container.remove_child(child)  
			child.queue_free() 
			
func _on_generic_button_pressed() -> void:
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")

func _on_friends_options_item_selected(index: int) -> void:
	current_request = REQUEST_TYPE.STATS
	var text = friends_user_name[index]
	http_node.get_request(Globals.backend_ip+"/profile/"+text+"/")

		
	
