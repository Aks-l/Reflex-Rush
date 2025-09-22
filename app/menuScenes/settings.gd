extends Control


func _on_generic_button_pressed() -> void:
	get_tree().change_scene_to_file("res://mainMenu/mainmenu.tscn")
