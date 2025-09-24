extends Node2D

@export var type: MoleType
@export var lifetime: float

@onready var sprite: Sprite2D = $Sprite2D
@onready var hit: CollisionShape2D = $CollisionShape2D

signal pressed(points: float)
signal missed(mole_type: MoleType)
signal vacated(coord: Vector2)

var occupying: Vector2 = Vector2.ZERO

var t: Timer

func _ready():
	_apply_type()
	_apply_timer()

func _apply_type() -> void:
	if type:
		if sprite:
			sprite.texture = type.texture
		# Only set lifetime from type if not already provided by spawner/game
		if lifetime <= 0.0 and type.lifetime > 0.0:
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
		var scoring = type.scoring
		var score: float
		if scoring and scoring.has_method("compute_score"):
			score = scoring.compute_score(type, t.time_left, lifetime)
		else:
			# Fallback: linear fraction of time left, clamped, multiplied by points
			var denom: float = max(lifetime, 0.0001)
			var frac: float = clampf(t.time_left / denom, 0.0, 1.0)
			score = float(type.points) * frac
		pressed.emit(score)
		queue_free()
		
func set_size(pixels: float) -> void:
	if not (sprite and sprite.texture and hit):
		return

	pixels = max(pixels, 8.0)

	var tex_size: Vector2 = sprite.texture.get_size()
	var k: float = pixels / max(tex_size.x, tex_size.y)
	sprite.centered = true
	sprite.position = Vector2.ZERO
	sprite.scale = Vector2(k, k)

	var vis_size := Vector2(
		tex_size.x * abs(sprite.scale.x),
		tex_size.y * abs(sprite.scale.y)
	)

	var rect := RectangleShape2D.new()
	rect.size = vis_size            
	hit.shape = rect

	hit.position = Vector2.ZERO
	hit.scale = Vector2.ONE     
	hit.disabled = false

func _on_tree_exited() -> void:
	emit_signal("vacated", occupying)
