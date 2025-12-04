extends BasePauseMenu
class_name SingleplayerPauseMenu

##Pause menu for singleplayer mode
##Pauses the game tree

@onready var resume_button: Button = $Panel/VBoxContainer/ResumeButton
@onready var quit_button: Button = $Panel/VBoxContainer/QuitButton

func _ready() -> void:
	super._ready()
	should_pause_tree = true
	
	if resume_button:
		resume_button.pressed.connect(resume)
	if quit_button:
		quit_button.pressed.connect(quit)

func _on_quit() -> void:
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")