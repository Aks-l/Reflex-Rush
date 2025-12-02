extends Control

var auth_screen_instance = null

@onready var single_player_button: Button = $VBoxContainer/SinglePlayerButton
@onready var multiplayer_button: Button = $VBoxContainer/GenericButton
@onready var limit_label: Label = $VBoxContainer/VBoxContainer/LimitLabel

#Auth UI
@onready var login_button: Button = get_node_or_null("VBoxContainer/VBoxContainer/AuthContainer/LoginButton")
@onready var logged_in_container: HBoxContainer = get_node_or_null("VBoxContainer/VBoxContainer/AuthContainer/LoggedInContainer")
@onready var username_label: Label = get_node_or_null("VBoxContainer/VBoxContainer/AuthContainer/LoggedInContainer/UsernameLabel")
@onready var logout_button: Button = get_node_or_null("VBoxContainer/VBoxContainer/AuthContainer/LoggedInContainer/LogoutButton")


func _ready() -> void:
	_update_limit_display()
	_update_button_states()
	_update_auth_ui()
	
	if Globals.is_authenticated():
		MatchLimiter.ranked_limits_updated.connect(_on_ranked_limits_updated)
		MatchLimiter.fetch_ranked_limits()
	
	#Connect button signals
	if login_button:
		login_button.pressed.connect(_on_login_button_pressed)
	if logout_button:
		logout_button.pressed.connect(_on_logout_button_pressed)

	# Play menu music
	SoundManager.play_menu_music()

##Handle ranked limits updated signal
func _on_ranked_limits_updated(_ranked_left: int) -> void:
	_update_limit_display()
	_update_button_states()

##Handle Leader Board button press
func _on_leader_board_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/leaderboard/leader_board.tscn")

##Handle Settings button press
func _on_settings_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/settings_menu/settings.tscn")


##Handle Quit button press
func _on_quit_pressed() -> void:
	get_tree().quit()

##Handle Single Player button press
func _on_single_player_button_pressed() -> void:
	MatchLimiter.record_match(false)
	
	var p := load("res://game.tscn") as PackedScene
	var game := p.instantiate()
	if game.has_method("set_seed"):
		game.set_seed(0)
	game.is_multiplayer = false
	get_tree().root.add_child(game)
	if get_tree().current_scene:
		get_tree().current_scene.queue_free()
	get_tree().current_scene = game

##Handle Multiplayer button press
func _on_multiplayer_pressed() -> void:
	get_tree().change_scene_to_file("res://server/multiplayer.tscn")

##Handle How To Play button press
func _on_how_to_play_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/how_to_play/how_to_play.tscn")

##Handle Stats button press
func _on_stats_button_pressed() -> void:
		get_tree().change_scene_to_file("res://menuScenes/stats/stats.tscn")
		
##Update the limit display label
func _update_limit_display() -> void:
	if limit_label:
		var total_left := MatchLimiter.get_total_remaining()
		var ranked_left := MatchLimiter.get_ranked_remaining()
		limit_label.text = "Total daily games left: %d\nRanked matches left: %d" % [total_left, ranked_left]

##Update button enabled/disabled states
func _update_button_states() -> void:
	var can_play_any := MatchLimiter.can_play_any()
	
	if single_player_button:
		single_player_button.disabled = not can_play_any
	
	if multiplayer_button:
		multiplayer_button.disabled = not can_play_any

##Update auth UI based on login state
func _update_auth_ui() -> void:
	if Globals.is_authenticated():
		#User is logged in -> show username and logout button
		if login_button:
			login_button.visible = false
		if logged_in_container:
			logged_in_container.visible = true
		if username_label:
			username_label.text = Globals.username
	else:
		#User is not logged in -> show login button
		if login_button:
			login_button.visible = true
		if logged_in_container:
			logged_in_container.visible = false

##Show login/register screen
func _on_login_button_pressed() -> void:
	if auth_screen_instance == null:
		var auth_scene = load("res://menuScenes/auth_screen/AuthScreen.tscn")
		auth_screen_instance = auth_scene.instantiate()
		add_child(auth_screen_instance)
		auth_screen_instance.tree_exited.connect(_on_auth_screen_closed)
	else:
		auth_screen_instance.queue_free()
		auth_screen_instance = null

##Called when auth screen is closed
func _on_auth_screen_closed() -> void:
	auth_screen_instance = null
	_update_auth_ui()
	
	if Globals.is_authenticated():
		if not MatchLimiter.ranked_limits_updated.is_connected(_on_ranked_limits_updated):
			MatchLimiter.ranked_limits_updated.connect(_on_ranked_limits_updated)
		MatchLimiter.fetch_ranked_limits()

##Logout and clear authentication
func _on_logout_button_pressed() -> void:
	if Globals.is_authenticated() and not Globals.refresh_token.is_empty():
		var http_request = HTTPRequest.new()
		add_child(http_request)
		http_request.request_completed.connect(_on_logout_completed)
		
		var body = JSON.stringify({"refreshToken": Globals.refresh_token})
		var headers = [
			"Content-Type: application/json",
			"Authorization: " + Globals.session_token
		]
		
		var error = http_request.request(Globals.backend_ip + "/auth/logout", headers, HTTPClient.METHOD_POST, body)
		if error != OK:
			print("Failed to send logout request")
			http_request.queue_free()
			Globals.clear_auth()
			_update_auth_ui()
	else:
		Globals.clear_auth()
		_update_auth_ui()

func _on_logout_completed(_result: int, response_code: int, _headers: PackedStringArray, _body: PackedByteArray) -> void:
	var http_request = get_node("HTTPRequest")
	if http_request:
		http_request.queue_free()
	
	# Clear local auth regardless of server response
	Globals.clear_auth()
	_update_auth_ui()
	
	if response_code == 200:
		print("Logged out successfully")
	else:
		print("Logout request failed: ", response_code)
