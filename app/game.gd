extends Control

## Using global classes via class_name for UI; SpawnRate is preloaded locally.
const SpawnRateUtil = preload("res://utils/SpawnRate.gd")
const PerformanceModUtil = preload("res://utils/PerformanceModifier.gd")

# How much the performance+streak modifiers affect mole lifetime (0=no effect, 1=full effect).
# At 0.4, lifetime is only moved 40% towards the fully modified value to avoid overly hard difficulty spikes.
const LIFETIME_EFFECT_STRENGTH := 0.4

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
var streak: int = 0
var on_fire_meter: int = 0
var potential_max_score: float = 0.0
var _performance_modifier: float = 0.0
@export var timer_path: NodePath = ^"GlobalTimer"
@export var topbar_path: NodePath = NodePath("")  # Assign to the TopBar node in the scene (instanced from res://ui/top_bar.tscn)
@export var base_spawn_wait_time: float = 1.2

@onready var timer: Timer = get_node_or_null(timer_path) as Timer
@onready var topbar: BaseTopBar = (
	get_node_or_null(topbar_path) as BaseTopBar
) if has_node(topbar_path) else NullTopBar.new()
@onready var spawn_timer: Timer = $SpawnTimer
@onready var game_over_ui: Control = $GameOver

func _ready():
	randomize() # Ensure RNG is seeded once 
	# Initialize TopBar via interface (NullTopBar absorbs calls if missing)
	topbar.set_score(score)
	topbar.set_streak(streak)
	topbar.set_time_left(timer.time_left if timer else 0.0)

	if timer:
		timer.start()
	if spawn_timer:
		var base_wait := SpawnRateUtil.wait_time(base_spawn_wait_time, streak)
		spawn_timer.wait_time = base_wait * SpawnRateUtil.on_fire_multiplier(on_fire_meter)
		spawn_timer.start()
	
func _process(_delta: float) -> void:
	if timer:
		topbar.set_time_left(timer.time_left)
	
func _on_gametimer_timeout() -> void:
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	for m in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(m):
			m.queue_free()
	game_over_ui.call("show_game_over", score)

func _on_spawntimer_timeout() -> void:
	var mole = mole_scene.instantiate()
	assign_random(mole)
	add_child(mole)
	# track with group for easy removal afterwards
	mole.add_to_group("spawned_moles")
	# Update potential score for red (positive points) moles only.
	if mole.type and mole.type.points > 0:
		potential_max_score += float(mole.type.points)
	_update_score_hud()

func assign_random(mole: Node2D):
	var spawnX = randf_range(spawn_area.position.x, spawn_area.position.x + spawn_area.size.x)
	var spawnY = randf_range(spawn_area.position.y, spawn_area.position.y + spawn_area.size.y)	
	mole.position = Vector2(spawnX, spawnY)
	
	
	# only red for testing = possible_moles[1]    possible_moles.pick_random()
	var chosen_mole: MoleType = possible_moles[1]
	mole.type = chosen_mole
	# Scale lifetime by current performance and streak spawn multiplier (combined)
	# PerformanceModUtil.compute takes ratio in [0,1]; stored in _performance_modifier.
	# SpawnRateUtil.multiplier decreases with higher streak; here it also shortens lifetime accordingly.
	if chosen_mole and chosen_mole.lifetime > 0.0:
		var spawn_mult: float = SpawnRateUtil.multiplier(streak)
		var perf_mult: float = _performance_modifier if _performance_modifier > 0.0 else 1.0
		var combined_mult: float = perf_mult * spawn_mult
		# Apply only a portion of the combined effect to lifetime to soften difficulty.
		# scaled_mult = lerp(1.0, combined_mult, LIFETIME_EFFECT_STRENGTH)
		var scaled_mult: float = lerp(1.0, combined_mult, LIFETIME_EFFECT_STRENGTH)
		mole.lifetime = chosen_mole.lifetime * scaled_mult
	
	mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)
	
func _on_mole_pressed(points:float) -> void:
	score += points
	_update_score_hud()
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
		on_fire_meter += 1
	elif points < 0.0:
		streak = 0
		on_fire_meter = max(on_fire_meter - 20, 0) ### Blue mole penalty to on-fire meter
	topbar.set_streak(streak)
	_update_spawn_timer_from_streak()

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
	# Missing a red (or other positive) reduces the on-fire meter slightly
	on_fire_meter = max(on_fire_meter - 6, 0) ### Miss penalty to on-fire meter
	topbar.set_streak(streak)
	_update_spawn_timer_from_streak()

func _update_score_hud() -> void:
	var max_score: float = max(potential_max_score, 0.0001)
	var ratio: float = clampf(score / max_score, 0.0, 1.0)
	_performance_modifier = PerformanceModUtil.compute(ratio)
	# Minimal UI: only update visible score; keep other values internal.
	if topbar:
		topbar.set_score(score)

func _update_spawn_timer_from_streak() -> void:
	if not is_instance_valid(spawn_timer):
		return
	var new_wait: float = SpawnRateUtil.wait_time(base_spawn_wait_time, streak)
	new_wait *= SpawnRateUtil.on_fire_multiplier(on_fire_meter)
	# Apply new wait time beginning next interval. If desired, we can also 
	# restart to take effect immediately; leaving as-is to avoid rhythm breaks.
	spawn_timer.wait_time = new_wait
	
	
