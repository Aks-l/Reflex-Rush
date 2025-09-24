extends Control

## Using global classes via class_name for UI; SpawnRate is preloaded locally.
const SpawnRateUtil = preload("res://utils/SpawnRate.gd")
const PerformanceModUtil = preload("res://utils/PerformanceModifier.gd")

# How much the performance+streak modifiers affect mole lifetime (0=no effect, 1=full effect).
# At 0.4, lifetime is only moved 40% towards the fully modified value to avoid overly hard difficulty spikes.
const LIFETIME_EFFECT_STRENGTH := 0.4

# On-fire meter tuning constants
# Subtracted when the player hits a negative-point (blue) mole; sharp penalty to discourage mistakes.
const ON_FIRE_PENALTY_HIT_NEGATIVE := 20
# Subtracted when a positive-point mole is missed (times out); small penalty to reflect lost momentum.
const ON_FIRE_PENALTY_MISS_POSITIVE := 6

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

var GRID_X = 4
var GRID_Y = 5
var spawn_map: Dictionary
var mole_size

func _ready():
	randomize() # Ensure RNG is seeded once 
	# Initialize TopBar via interface (NullTopBar absorbs calls if missing)
	topbar.set_score(score)
	topbar.set_streak(streak)
	topbar.set_time_left(timer.time_left if timer else 0.0)

	spawn_map = build_spawn_map(GRID_X, GRID_Y)
	mole_size = get_mole_size(GRID_X, GRID_Y)
	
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
	if not assign_random(mole):
		mole.queue_free()
		return

	add_child(mole)
	mole.set_size(mole_size)
	mole.add_to_group("spawned_moles")
	# Update potential score for red (positive points) moles only.
	if mole.type and mole.type.points > 0:
		potential_max_score += float(mole.type.points)
	_update_score_hud()

func assign_random(mole: Node2D) -> bool:
	var target: Vector2 = pick_free_location()
	if target == null:
		return false

	# place + remember occupancy
	mole.position = target
	mole.occupying = target  # var occupying: Vector2 on mole.gd

	# mark this cell free when the mole leaves
	mole.connect("tree_exited", func():
		if spawn_map.has(target):
			spawn_map[target] = false
	)

	# --- Mole type + gameplay signals ---
	var chosen_mole: MoleType = null
	if possible_moles.size() > 0:
		# chosen_mole = possible_moles[1] # only red for testing
		chosen_mole = possible_moles.pick_random()
		mole.type = chosen_mole
	else:
		push_warning("possible_moles is empty; spawned mole has no type.")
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

	# Connect gameplay signals (assuming mole.gd defines them)
	if mole.has_signal("pressed"):
		mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)

	return true

func _on_mole_pressed(points:float) -> void:
	score += points
	_update_score_hud()
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
		on_fire_meter += 1
	elif points < 0.0:
		streak = 0
		on_fire_meter = max(on_fire_meter - ON_FIRE_PENALTY_HIT_NEGATIVE, 0) ### Blue mole penalty to on-fire meter
	topbar.set_streak(streak)
	_update_spawn_timer_from_streak()

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
	# Missing a red (or other positive) reduces the on-fire meter slightly
	on_fire_meter = max(on_fire_meter - ON_FIRE_PENALTY_MISS_POSITIVE, 0) ### Miss penalty to on-fire meter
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
	
func get_spawn_locations(grid_x: int, grid_y: int, area: Rect2 = spawn_area) -> Array[Vector2]:

	var inner := Rect2(area.position, area.size )

	var cell_w: float = inner.size.x / grid_x
	var cell_h: float = inner.size.y / grid_y

	var points: Array[Vector2] = []
	points.resize(grid_x * grid_y)

	var i := 0
	for row in range(grid_y):
		var y := inner.position.y + (row + 0.5) * cell_h
		for col in range(grid_x):
			var x := inner.position.x + (col + 0.5) * cell_w
			points[i] = Vector2(x, y)
			i += 1
	return points

func get_mole_size(x, y):
	var cell_w: float = spawn_area.size.x / x
	var cell_h: float = spawn_area.size.y / y
	return min(cell_w, cell_h) * 0.8


func pick_free_location() -> Variant:
	var free_locations: Array[Vector2] = []
	for loc in spawn_map.keys():
		if not spawn_map[loc]: # false/0 means free
			free_locations.append(loc)
	if free_locations.is_empty():
		return null
	var chosen: Vector2 = free_locations.pick_random()
	spawn_map[chosen] = true # mark occupied
	return chosen

func build_spawn_map(grid_x: int, grid_y: int, area: Rect2 = spawn_area) -> Dictionary:
	var map := {}
	var cell_w: float = area.size.x / grid_x
	var cell_h: float = area.size.y / grid_y
	for row in range(grid_y):
		var y := area.position.y + (row + 0.5) * cell_h
		for col in range(grid_x):
			var x := area.position.x + (col + 0.5) * cell_w
			map[Vector2(x, y)] = false  # free
	return map
