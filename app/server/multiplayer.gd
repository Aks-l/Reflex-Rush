extends Control

@onready var CasualButton: Button = %Casual
@onready var RankedButton: Button = %Ranked
@onready var BackButton: Button = %Back

const mm_scene = "res://server/queue.tscn"

func _ready():
	CasualButton.pressed.connect(join_mm.bind("casual"))
	RankedButton.pressed.connect(join_mm.bind("ranked"))
	BackButton.pressed.connect(back)

func back():
	WSHandlers.dequeue(MatchContext.ws, MatchContext.player_id)
	get_tree().change_scene_to_file("res://menuScenes/main_menu/mainmenu.tscn")

func join_mm(_mode: String):
	var mm = load(mm_scene) as PackedScene
	mm = mm.instantiate()
	mm.mode = _mode
	CasualButton.queue_free()
	RankedButton.queue_free()
	add_child(mm)
