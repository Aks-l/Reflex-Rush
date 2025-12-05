extends Node2D

@export var type: MoleType
@export var lifetime: float
@export var min_brightness: float = 0.55 # Lowest brightness so moles remain visible and looks good - yet visual feedback of points.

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
	set_process(true)

func _process(_delta: float) -> void:
	# Visualize remaining points/time by fading towards black at a speed
	# determined by the effective lifetime (after modifiers).
	if not sprite:
		return
	# Keep negative-point moles (e.g., blue) static in color
	if type and type.points < 0:
		sprite.modulate = Color(1, 1, 1, 1)
		return
	if t and lifetime > 0.0:
		sprite.modulate = _compute_fade_modulate(t.time_left, lifetime, min_brightness)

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
		# Play appropriate sound based on mole type
		if type and type.points < 0:
			# Blue moles (negative points): thunder sound + screen flash
			SoundManager.play_thunder()

			# Trigger screen flash effect
			var game_node = get_parent()
			if game_node and game_node.has_method("flash_screen"):
				game_node.flash_screen()
		else:
			# All other moles: click sound
			SoundManager.play_mole_click()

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
		
## Returns a grayscale modulate color that linearly fades towards black
## based on remaining time. Fades at different speeds for different lifetimes.
static func _compute_fade_modulate(time_left: float, effective_lifetime: float, min_brightness: float = 0.4) -> Color:
	var denom: float = max(effective_lifetime, 0.0001)
	var frac: float = clampf(time_left / denom, 0.0, 1.0)
	var brightness: float = lerp(min_brightness, 1.0, frac)
	return Color(brightness, brightness, brightness, 1.0)
		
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
