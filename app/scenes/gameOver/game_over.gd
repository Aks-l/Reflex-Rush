extends Control

@onready var score_label = $VBoxContainer/Label
@onready var exit_button = $VBoxContainer/Exit

func _ready() -> void:
	visible = false
	exit_button.pressed.connect(_on_exit_pressed)
	
	## MAKE SURE NOT TO PAUSE BUTTONS OF GAME OVER SCREEN
	exit_button.process_mode  = Node.PROCESS_MODE_WHEN_PAUSED

func show_game_over(score: float) -> void:
	score_label.text = "Score: %.2f" % score
	get_tree().paused = true
	visible = true

##Show game over for ranked match with result
func show_game_over_ranked(my_score: float, opp_score: float) -> void:
	var result_text: String
	if my_score > opp_score:
		result_text = "Victory!"
	elif my_score < opp_score:
		result_text = "Defeat"
	else:
		result_text = "Draw"
	
	score_label.text = "%s\nYour Score: %.2f\nOpponent: %.2f" % [result_text, my_score, opp_score]
	get_tree().paused = true
	visible = true

##Show game over when opponent resigns
func show_game_over_resigned(score: float) -> void:
	score_label.text = "Victory!\nOpponent resigned\nYour Score: %.2f" % score
	get_tree().paused = true
	visible = true
	
func _on_exit_pressed() -> void:
	get_tree().paused = false
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")
