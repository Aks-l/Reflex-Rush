extends Control

@onready var CasualButton: Button = %Casual
@onready var RankedButton: Button = %Ranked
@onready var BackButton: Button = %Back

const mm_scene = "res://scenes/multiplayer/queue.tscn"

func _ready():
	CasualButton.pressed.connect(join_mm.bind("casual"))
	RankedButton.pressed.connect(join_mm.bind("ranked"))
	BackButton.pressed.connect(back)
	
	_update_button_states()
	MatchLimiter.ranked_limits_updated.connect(_on_ranked_limits_updated)
	MatchLimiter.fetch_ranked_limits()

func _on_ranked_limits_updated(_ranked_left: int) -> void:
	_update_button_states()

func _update_button_states() -> void:
	RankedButton.disabled = not MatchLimiter.can_play_ranked()

func back():
	WSHandlers.dequeue(MatchContext.ws)
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")
						
func join_mm(_mode: String):
	var mm = load(mm_scene) as PackedScene
	mm = mm.instantiate()
	mm.mode = _mode
	CasualButton.queue_free()
	RankedButton.queue_free()
	add_child(mm)
