extends Control

var _match_limiter: MatchLimiter

@onready var single_player_button: Button = $VBoxContainer/SinglePlayerButton
@onready var multiplayer_button: Button = $VBoxContainer/GenericButton
@onready var limit_label: Label = $LimitLabel

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	_match_limiter = MatchLimiter.new()
	_update_limit_display()
	_update_button_states()

	# Play menu music
	SoundManager.play_menu_music()


func _on_leader_board_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/leaderboard/leader_board.tscn")


func _on_settings_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/settings_menu/settings.tscn")


func _on_quit_pressed() -> void:
	get_tree().quit()

func _on_single_player_button_pressed() -> void:
	_match_limiter.record_match(false)
	
	var p := load("res://game.tscn") as PackedScene
	var game := p.instantiate()
	if game.has_method("set_seed"):
		game.set_seed(0)
	game.is_multiplayer = false
	get_tree().root.add_child(game)
	if get_tree().current_scene:
		get_tree().current_scene.queue_free()
	get_tree().current_scene = game

func _on_multiplayer_pressed() -> void:
	# TODO: Move limiter recording to connectmm.gd when match_found is received
	# Should count ALL matches (casual + ranked) when match is actually found (not when queuing)
	# Backend needs to send "mode" field in match_found message to pass correct is_ranked parameter
	_match_limiter.record_match(true)  # Temporary: assumes ranked until TODO is fixed
	get_tree().change_scene_to_file("res://server/multiplayer.tscn")

func _on_how_to_play_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/how_to_play/how_to_play.tscn")

func _on_stats_button_pressed() -> void:
		get_tree().change_scene_to_file("res://menuScenes/stats/stats.tscn")
		
## Update the limit display label
func _update_limit_display() -> void:
	if limit_label:
		var total_left := _match_limiter.get_total_remaining()
		var ranked_left := _match_limiter.get_ranked_remaining()
		limit_label.text = "Total daily games left: %d\nRanked matches left: %d" % [total_left, ranked_left]

## Update button enabled/disabled states
func _update_button_states() -> void:
	var can_play_any := _match_limiter.can_play_any()
	
	if single_player_button:
		single_player_button.disabled = not can_play_any
	
	if multiplayer_button:
		multiplayer_button.disabled = not can_play_any
