extends Control

## Using global classes via class_name for UI; helpers are preloaded locally.
const SpawnRateUtil = preload("res://utils/SpawnRate.gd")
const PerformanceModUtil = preload("res://utils/PerformanceModifier.gd")
const ScoreManager = preload("res://utils/ScoreManager.gd")
const LIFETIME_EFFECT_STRENGTH := 0.4 # Lifetime scaling blend for performance/on-fire (0=no effect, 1=full effect).

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]
var _score_mgr: ScoreManager
@export var timer_path: NodePath = ^"GlobalTimer"
@export var topbar_path: NodePath = NodePath("")  # Assign to the TopBar node in the scene (instanced from res://ui/top_bar.tscn)
@export var base_spawn_wait_time: float = 1.2
@onready var timer: Timer = get_node_or_null(timer_path) as Timer
@onready var topbar: BaseTopBar = (
	get_node_or_null(topbar_path) as BaseTopBar
) if has_node(topbar_path) else NullTopBar.new()
@onready var spawn_timer: Timer = $SpawnTimer
@onready var game_over_ui: Control = $GameOver

var rng := RandomNumberGenerator.new()
var ws: WebSocketPeer

var GRID_X = 4
var GRID_Y = 5
var spawn_map: Dictionary
var mole_size

func set_seed(_seed:int):
	rng.seed = _seed

func _ready():
	# Initialize TopBar via interface (NullTopBar absorbs calls if missing)
	ws = MatchContext.ws
	_score_mgr = ScoreManager.new()
	topbar.set_score(_score_mgr.score)
	topbar.set_streak(_score_mgr.streak)
	topbar.set_time_left(timer.time_left if timer else 0.0)

	spawn_map = build_spawn_map(GRID_X, GRID_Y)
	mole_size = get_mole_size(GRID_X, GRID_Y)
	
	if timer:
		timer.start()
	if spawn_timer:
		spawn_timer.wait_time = base_spawn_wait_time # initial wait time
		spawn_timer.start()
	
func _process(_delta: float) -> void: 
	if timer:
		topbar.set_time_left(timer.time_left)
	
	if ws:
		ws.poll()
		var st := ws.get_ready_state()
		if st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
			var resp = WSHandlers.recieve_messages(ws)

func _on_gametimer_timeout() -> void:
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	for m in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(m):
			m.queue_free()
	game_over_ui.call("show_game_over", _score_mgr.score)
	local_save_game(_score_mgr.score)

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
	var chosen_mole: MoleType = null
	if possible_moles.size() > 0:
		# chosen_mole = possible_moles[1] # only red for testing
		var i := rng.randi_range(0, possible_moles.size() - 1)
		chosen_mole = possible_moles[i]
		mole.type = chosen_mole
		_score_mgr.register_potential(chosen_mole) # update potential max score
	else:
		push_warning("possible_moles is empty; spawned mole has no type.")

	# Scale lifetime softly by current performance and on-fire meter (streak does not affect lifetime)
	# PerformanceModUtil.compute takes ratio in [0,1]; stored in _performance_modifier.
	if chosen_mole and chosen_mole.lifetime > 0.0:
		var scaled_mult: float = _score_mgr.lifetime_multiplier(LIFETIME_EFFECT_STRENGTH)
		mole.lifetime = chosen_mole.lifetime * scaled_mult

	# Connect gameplay signals (assuming mole.gd defines them)
	if mole.has_signal("pressed"):
		mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)
	return true

func _on_mole_pressed(points:float) -> void: # update score/streak/on-fire and HUD.
	_score_mgr.on_press(points)
	_update_score_hud()
	topbar.set_streak(_score_mgr.streak)
	_update_spawn_timer()

func _on_mole_missed(mole_type: MoleType) -> void: # reset as needed and update HUD.
	_score_mgr.on_miss(mole_type)
	topbar.set_streak(_score_mgr.streak)
	_update_spawn_timer()

func _update_score_hud() -> void: 	## Push score value to HUD.
	if topbar:
		topbar.set_score(_score_mgr.score)

func _update_spawn_timer() -> void:
	if not is_instance_valid(spawn_timer): # Guard: spawn_timer may be null/freed during teardown or scene switches.
		return
	var new_wait: float = base_spawn_wait_time * _score_mgr.spawn_rate_multiplier()
	spawn_timer.wait_time = new_wait
	
################################################## Grid and spawn location management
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
	var idx := rng.randi_range(0, free_locations.size() - 1)
	var chosen: Vector2 = free_locations[idx]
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

## Save the game data as JSON to a local NDJSON file, creates file if none exists
##
func local_save_game(score: float, name: String = "guest") -> void:
	var path := "user://leaderboard.ndjson"
	var entry := {"name": name, "score": score}

	var f: FileAccess

	if FileAccess.file_exists(path):
		# Opens without overwriting file contents
		f = FileAccess.open(path, FileAccess.READ_WRITE)
		if f == null:
			push_warning("Couldn't open existing leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return
		f.seek_end()
	else:
		# Creates a new file if none exists
		f = FileAccess.open(path, FileAccess.WRITE_READ)
		if f == null:
			push_warning("Couldn't create leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return

	f.store_line(JSON.stringify(entry)) #Ensures newline at the end of file
	f.flush()
	f.close()
