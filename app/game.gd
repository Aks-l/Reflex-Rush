extends Control

## Using global classes via class_name for UI; SpawnRate is preloaded locally.
const SpawnRateUtil = preload("res://utils/SpawnRate.gd")

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
var streak: int = 0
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
		spawn_timer.wait_time = SpawnRateUtil.wait_time(base_spawn_wait_time, streak)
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

func assign_random(mole: Node2D):
	var spawnX = randf_range(spawn_area.position.x, spawn_area.position.x + spawn_area.size.x)
	var spawnY = randf_range(spawn_area.position.y, spawn_area.position.y + spawn_area.size.y)	
	mole.position = Vector2(spawnX, spawnY)
	
	var chosen_mole: MoleType = possible_moles.pick_random()
	mole.type = chosen_mole
	
	mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)
	
func _on_mole_pressed(points:float) -> void:
	score += points
	topbar.set_score(score)
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
	elif points < 0.0:
		streak = 0
	topbar.set_streak(streak)
	_update_spawn_timer_from_streak()

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
	topbar.set_streak(streak)
	_update_spawn_timer_from_streak()

func _update_spawn_timer_from_streak() -> void:
	if not is_instance_valid(spawn_timer):
		return
	var new_wait: float = SpawnRateUtil.wait_time(base_spawn_wait_time, streak)
	# Apply new wait time beginning next interval. If desired, we can also 
	# restart to take effect immediately; leaving as-is to avoid rhythm breaks.
	spawn_timer.wait_time = new_wait
	
	
