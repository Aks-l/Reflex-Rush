extends Control

const BaseTopBar = preload("res://ui/base_top_bar.gd")
const NullTopBar = preload("res://ui/null_top_bar.gd")

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
var streak: int = 0
@export var timer_path: NodePath = ^"GlobalTimer"
@export var topbar_path: NodePath = NodePath("")  # Assign to the TopBar node in the scene (instanced from res://ui/top_bar.tscn)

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
	print(ProjectSettings.globalize_path("user://"))
	# Initialize TopBar via interface (NullTopBar absorbs calls if missing)
	topbar.set_score(score)
	topbar.set_streak(streak)
	topbar.set_time_left(timer.time_left if timer else 0.0)

	spawn_map = build_spawn_map(GRID_X, GRID_Y)
	mole_size = get_mole_size(GRID_X, GRID_Y)
	
	if timer:
		timer.start()
	if spawn_timer:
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
	local_save_game(score)

func _on_spawntimer_timeout() -> void:
	var mole = mole_scene.instantiate()
	if not assign_random(mole):
		mole.queue_free()
		return

	add_child(mole)
	mole.set_size(mole_size)
	mole.add_to_group("spawned_moles")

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
	if possible_moles.size() > 0:
		var chosen_mole: MoleType = possible_moles.pick_random()
		mole.type = chosen_mole
	else:
		push_warning("possible_moles is empty; spawned mole has no type.")

	# Connect gameplay signals (assuming mole.gd defines them)
	if mole.has_signal("pressed"):
		mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)

	return true

func _on_mole_pressed(points:float) -> void:
	score += points
	topbar.set_score(score)
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
	elif points < 0.0:
		streak = 0
	topbar.set_streak(streak)

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
	topbar.set_streak(streak)
	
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

## Save the game data as JSON to a local NDJSON file (append safely)
func local_save_game(score: float, name: String = "guest") -> void:
	var path := "user://leaderboard.ndjson"
	var entry := {"name": name, "score": score}

	var f: FileAccess

	if FileAccess.file_exists(path):
		# Open without truncating, then append at EOF
		f = FileAccess.open(path, FileAccess.READ_WRITE)
		if f == null:
			push_warning("Couldn't open existing leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return
		f.seek_end()
	else:
		# Create the file the first time
		f = FileAccess.open(path, FileAccess.WRITE_READ)
		if f == null:
			push_warning("Couldn't create leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return
		# New file starts empty; already at position 0

	f.store_line(JSON.stringify(entry))  # adds newline for NDJSON
	f.flush()
	f.close()
