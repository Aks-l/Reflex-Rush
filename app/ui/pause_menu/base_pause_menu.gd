extends Control
class_name BasePauseMenu

##Base pause menu class
##Provides interface for pause menus

signal resume_requested
signal quit_requested

@export var should_pause_tree: bool = true ##Enable/disable pausing the game tree

func _ready() -> void:
	hide()
	process_mode = Node.PROCESS_MODE_ALWAYS

##Pause the game and show meny
func pause() -> void:
	show()
	if should_pause_tree:
		get_tree().paused = true

##Resume the game and hide menu
func resume() -> void:
	_close_menu()
	resume_requested.emit()

##Quit/exit to main menu
func quit() -> void:
	_close_menu()
	quit_requested.emit()
	_on_quit()

##Hide menu and unpause if needed
func _close_menu() -> void:
	hide()
	if should_pause_tree:
		get_tree().paused = false

##Should be overridden with given quit bahavioiur
func _on_quit() -> void:
	pass
