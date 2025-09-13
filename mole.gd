extends Node2D

@export var lifetime := 2.0

func _ready():
	var t = Timer.new()
	t.wait_time = lifetime
	t.one_shot = true
	add_child(t)
	t.timeout.connect(_on_timeout)
	t.start()

func _on_timeout():
	queue_free()

func _on_click_mole(viewport: Node, event: InputEvent, shape_idx: int) -> void:
	if event is InputEventMouseButton and event.pressed and event.button_index == MOUSE_BUTTON_LEFT:
		queue_free()
