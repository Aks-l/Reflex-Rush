extends Node2D

@export var type: MoleType
@export var lifetime: float

@onready var sprite: Sprite2D = $Sprite2D
@onready var hit: CollisionShape2D = $CollisionShape2D

signal pressed(points: float)
signal missed(mole_type: MoleType)

var t: Timer

func _ready():
	_apply_type()
	_apply_timer()

func _apply_type() -> void:
	if type:
		if sprite:
			sprite.texture = type.texture
		if type.lifetime > 0.0:
			lifetime = type.lifetime

func _apply_timer():
	t = Timer.new()
	t.wait_time = lifetime
	t.one_shot = true
	add_child(t)
	t.timeout.connect(_on_timeout)
	t.start()

func _on_timeout():
	# Notify game that this mole was missed (timed out)
	missed.emit(type)
	queue_free()

func _on_click_mole(_viewport: Node, event: InputEvent, _shape_idx: int) -> void:
	if (event is InputEventMouseButton and event.pressed and event.button_index == MOUSE_BUTTON_LEFT) or (event is InputEventScreenTouch and event.pressed):
		pressed.emit(type.points*t.time_left)
		print(type.points * t.time_left)
		queue_free()

func set_size(pixels: float) -> void:
	if sprite and sprite.texture:
		var tex_size := sprite.texture.get_size()
		var scale_factor : float = pixels / max(tex_size.x, tex_size.y)
		sprite.scale = Vector2.ONE * scale_factor
		sprite.centered = true
		self.position -= Vector2.ZERO 
		
	if hit and hit.shape:
		var r := hit.shape
		if r is RectangleShape2D:
			r.size = Vector2(pixels, pixels)
		elif r is CircleShape2D:
			r.radius = pixels * 0.5
		
		hit.position = Vector2.ZERO
