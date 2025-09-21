extends Control

@onready var retry_button = $VBoxContainer/HBoxContainer/Retry
@onready var exit_button = $VBoxContainer/HBoxContainer/Exit

func _ready() -> void:
	visible = false
	retry_button.pressed.connect(_on_retry_pressed)
	exit_button.pressed.connect(_on_exit_pressed)
	

	retry_button.process_mode = Node.PROCESS_MODE_WHEN_PAUSED
	exit_button.process_mode  = Node.PROCESS_MODE_WHEN_PAUSED

func show_game_over() -> void:
	get_tree().paused = true
	visible = true

func _on_retry_pressed() -> void:
	get_tree().paused = false
	get_tree().reload_current_scene()
	
func _on_exit_pressed() -> void:
	print("p")
	get_tree().paused = false
	get_tree().change_scene_to_file("res://mainMenu/mainmenu.tscn")
