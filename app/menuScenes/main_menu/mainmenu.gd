extends Control


# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	pass # Replace with function body.


# Called every frame. 'delta' is the elapsed time since the previous frame.
func _process(delta: float) -> void:
	pass


func _on_leader_board_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/leader_board.tscn")


func _on_settings_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/settings_menu/settings.tscn")


func _on_quit_pressed() -> void:
	get_tree().quit()


func _on_single_player_button_pressed() -> void:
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
	get_tree().change_scene_to_file("res://server/multiplayer.tscn")


func _on_how_to_play_pressed() -> void:
	get_tree().change_scene_to_file("res://menuScenes/how_to_play/how_to_play.tscn")
