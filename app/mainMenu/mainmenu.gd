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
	get_tree().change_scene_to_file("res://game.tscn")
