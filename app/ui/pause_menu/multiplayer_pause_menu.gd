extends BasePauseMenu
class_name MultiplayerPauseMenu

##Pause menu for multiplayer mode
##Does not pause the game

signal surrender_requested

@onready var resume_button: Button = $Panel/VBoxContainer/ResumeButton
@onready var surrender_button: Button = $Panel/VBoxContainer/SurrenderButton


func _ready() -> void:
	super._ready()
	should_pause_tree = false
	
	if resume_button:
		resume_button.pressed.connect(resume)
	if surrender_button:
		surrender_button.pressed.connect(surrender)


##Surrender the match, close websocket, and return to main menu
##Opponent wins when player surrenders
func surrender() -> void:
	_close_menu()
	surrender_requested.emit()
	
	if MatchContext.ws:
		print("surrendering")
		WSHandlers.surrender(MatchContext.ws)
		MatchContext.ws.close()
		MatchContext.ws = null
	
	MatchContext.reset()
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")
