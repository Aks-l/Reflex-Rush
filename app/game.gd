extends Control

const ScoreManager = preload("res://utils/ScoreManager.gd")
const SingleplayerPauseMenu = preload("res://ui/pause_menu/singleplayer_pause_menu.tscn")
const MultiplayerPauseMenu = preload("res://ui/pause_menu/multiplayer_pause_menu.tscn")
const SinglePlayerTopBar = preload("res://ui/top_bar.tscn")
const MultiplayerPlayerTopBar = preload("res://ui/top_bar_mp.tscn")
const LIFETIME_EFFECT_STRENGTH := 0.4 # Lifetime scaling blend for performance/on-fire (0=no effect, 1=full effect).

@export var mole_scene: PackedScene ##Scene for the mole to spawn
@export var spawn_area: Rect2		##Area in which moles can spawn, determines grid dimensions
@export var possible_moles: Array[MoleType] ##Possible moles, used by mole spawner
@export var timer_path: NodePath = ^"GlobalTimer" ##Path to game timer node
 # Assign to the TopBar node in the scene (instanced from res://ui/top_bar.tscn)
@export var base_spawn_wait_time: float = 1.2
@export var is_multiplayer: bool = false  ##If multiplayeer mode, affects pause menu behaviour
@export var game_mode: String = MatchContext.mode
@export var _is_versus = false
var _game_total_time: int
var _vs: VersusHandler

##Seeded gameplay configuration
@export_group("Seeded Gameplay")
##Enable/disable seeded gameplay
@export var enable_seeded_gameplay: bool = false
##Seed value, 0 to use timestamp
@export var game_seed: int = 0

##Ruleset configuration
@export_group("Gameplay Ruleset")
##Selected ruleset
@export var ruleset: GameplayRuleset

@onready var timer: Timer = get_node_or_null(timer_path) as Timer

@onready var spawn_timer: Timer = $SpawnTimer
@onready var game_over_ui: Control = $GameOver
@onready var grid_manager: GridManager = $GridManager
@onready var spawn_controller: SpawnController = $SpawnController
@onready var mole_spawner: MoleSpawner = $MoleSpawner


var _score_mgr: ScoreManager
var _rng := RandomNumberGenerator.new()
var _actual_seed: int = 0
var mole_size: float
var _pause_menu: BasePauseMenu = null
var topbar


func _set_seed(_seed:int):
	_rng.seed = _seed

func _ready():
	if is_multiplayer:
		topbar = MultiplayerPlayerTopBar
		if MatchContext.mode == "versus":
			versus_game(MatchContext.seed)
			return
	else:
		topbar = SinglePlayerTopBar
	topbar = topbar.instantiate() as BaseTopBar
	add_child(topbar)

	if enable_seeded_gameplay:
		if game_seed == 0:
			_actual_seed = Time.get_ticks_msec()
		else:
			_actual_seed = game_seed
		_rng.seed = _actual_seed
	else:
		_rng.randomize()
		_actual_seed = _rng.seed

	#Load default ruleset if none assigned
	if not ruleset:
		ruleset = _load_ruleset_from_settings()

		if not ruleset:
			ruleset = load("res://game/gameplay/rulesets/default_ruleset.tres")
			push_warning("No ruleset assigned, using default_ruleset.tres")
	
	var ruleset_display_name = ruleset.ruleset_name if (ruleset and not ruleset.ruleset_name.is_empty()) else "Unnamed"	
	
	#Initialize score manager
	_score_mgr = ScoreManager.new()

	grid_manager.spawn_area = spawn_area
	grid_manager.initialize(ruleset.initial_grid_x, ruleset.initial_grid_y, _rng)
	grid_manager.grid_expanded.connect(_on_grid_expanded)

	spawn_controller.ruleset = ruleset
	spawn_controller.initialize(_rng, _score_mgr)
	spawn_controller.should_spawn_mole.connect(_on_should_spawn_mole)

	mole_spawner.mole_scene = mole_scene
	mole_spawner.possible_moles = possible_moles
	mole_spawner.initialize(_rng, _score_mgr, grid_manager, self)

	#Connecting pause menu
	if topbar is TopBar:
		(topbar as TopBar).pause_button_pressed.connect(_on_pause_button_pressed)

	mole_size = grid_manager.get_mole_size()

	if timer:
		timer.start()
	if spawn_timer:
		spawn_timer.wait_time = spawn_controller.get_next_spawn_delay()
		spawn_timer.start()


##Get the seed being used for this game
func get_game_seed() -> int:
	return _actual_seed


##Load ruleset from user settings
func _load_ruleset_from_settings() -> GameplayRuleset:
	var config = ConfigFile.new()
	var config_path = "user://settings.cfg"
	
	var err = config.load(config_path)
	if err != OK:
		return null  # No settings file
	
	var ruleset_name = config.get_value("gameplay", "ruleset", "")
	if ruleset_name.is_empty():
		return null
	
	match ruleset_name:
		"Calm":
			return load("res://game/gameplay/rulesets/calm_ruleset.tres")
		"Intense":
			return load("res://game/gameplay/rulesets/intense_ruleset.tres")
		"Default":
			return load("res://game/gameplay/rulesets/default_ruleset.tres")
		_:
			return null
	

func _process(_delta: float) -> void: 
	if timer:
		topbar.set_time_left(timer.time_left)
	var ws = MatchContext.ws
	if ws:
		ws.poll()
		var st := ws.get_ready_state()
		if st == WebSocketPeer.STATE_OPEN or st == WebSocketPeer.STATE_CLOSING:
			var resp = WSHandlers.recieve_messages(ws)
			if resp:
				# Update top bar with opponent's score (multiplayer)
				if resp.type == "score_update":
					topbar.set_opp_score(resp.score)
				# Remove mole opponent clicked (versus mode)
				if resp.type == "receive_click":
					_vs.recieve_opponent_click(resp.coordx, resp.coordy, resp.timestamp)
	if _vs and _vs.is_active() and timer:
		var elapsed := (_game_total_time - timer.time_left)
		_vs.play_until(elapsed)


	var new_grid = spawn_controller.check_grid_expansion(grid_manager.get_grid_dimensions())
	if new_grid:
		grid_manager.expand_grid(new_grid.x, new_grid.y)


##Shows game over when time runs out
func _on_gametimer_timeout() -> void:
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	for m in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(m):
			m.queue_free()
	game_over_ui.call("show_game_over", _score_mgr.score)
	local_save_game(_score_mgr.score)
	
	MatchContext.ws = WSHandlers.close_connection(MatchContext.ws)


##Called when spawn timer times out
func _on_spawntimer_timeout() -> void:
	var next_wait = spawn_controller.on_spawn_timer_timeout()
	spawn_timer.wait_time = next_wait
	spawn_timer.start()


##Called when spawn controller signals a mole should spawn
func _on_should_spawn_mole() -> void:
	mole_spawner.spawn_mole(mole_size, _on_mole_pressed, _on_mole_missed)


##Called when a mole is pressed
func _on_mole_pressed(points:float) -> void:
	_score_mgr.on_press(points)
	_update_score_hud()

	topbar.set_streak(_score_mgr.streak)
	_update_spawn_timer()
	print("mole pressed")
	if MatchContext.ws:
		print("sending msg")
		WSHandlers.send_score(MatchContext.ws, MatchContext.player_id, _score_mgr.score)

##Called when a mole is missed (times out)
func _on_mole_missed(mole_type: MoleType) -> void:
	_score_mgr.on_miss(mole_type)

	topbar.set_streak(_score_mgr.streak)
	_update_spawn_timer()


##Push score value to HUD
func _update_score_hud() -> void:
	if topbar:
		topbar.set_score(_score_mgr.score)



func _update_spawn_timer() -> void:
	if not is_instance_valid(spawn_timer):
		return
	spawn_timer.wait_time = spawn_controller.get_spawn_wait_time()


##Called when grid manager expands the grid
func _on_grid_expanded(new_size: Vector2i) -> void:
	mole_size = grid_manager.get_mole_size()

	for mole in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(mole) and mole.has_method("set_size"):
			mole.set_size(mole_size)


##Save game data as JSON to local NDJSON file
func local_save_game(score: float, name: String = "guest") -> void:
	var path := "user://leaderboard.ndjson"
	var entry := {
		"name": name, 
		"score": score,
		"seed": _actual_seed,
		"seeded": enable_seeded_gameplay,
		"ruleset": ruleset.resource_path if ruleset else "unknown",
		"ruleset_name": ruleset.ruleset_name if (ruleset and not ruleset.ruleset_name.is_empty()) else "Unnamed",
		"timestamp": Time.get_unix_time_from_system()
	}	

	var f: FileAccess

	if FileAccess.file_exists(path):
		f = FileAccess.open(path, FileAccess.READ_WRITE)

		if f == null:
			push_warning("Couldn't open existing leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return

		f.seek_end()

	else:
		f = FileAccess.open(path, FileAccess.WRITE_READ)

		if f == null:
			push_warning("Couldn't create leaderboard: %s (err %d)"
				% [path, FileAccess.get_open_error()])
			return

	f.store_line(JSON.stringify(entry))
	f.flush()
	f.close()


##Creates pause menu if none exists, then shows it
func _on_pause_button_pressed() -> void:
	if _pause_menu == null:
		_create_pause_menu()
	_pause_menu.pause()


##Create and setup pause menu dynamically
func _create_pause_menu() -> void:
	var menu_scene = MultiplayerPauseMenu if is_multiplayer else SingleplayerPauseMenu

	_pause_menu = menu_scene.instantiate()
	add_child(_pause_menu)

	_pause_menu.resume_requested.connect(_on_pause_menu_closed)
	_pause_menu.quit_requested.connect(_on_pause_menu_closed)


##Frees pause menu when closed
func _on_pause_menu_closed() -> void:
	_pause_menu.queue_free()
	_pause_menu = null

func versus_game(seed: int) -> void:
	
	topbar = MultiplayerPlayerTopBar.instantiate() as BaseTopBar
	add_child(topbar)
	if topbar is TopBar:
		(topbar as TopBar).pause_button_pressed.connect(_on_pause_button_pressed)
		
		
	_actual_seed = seed
	_rng.seed = seed


	_score_mgr = ScoreManager.new()
	grid_manager.spawn_area = spawn_area
	grid_manager.initialize(ruleset.initial_grid_x if ruleset else 3, ruleset.initial_grid_y if ruleset else 3, _rng)
	grid_manager.grid_expanded.connect(_on_grid_expanded)

	mole_spawner.mole_scene = mole_scene
	mole_spawner.possible_moles = possible_moles
	mole_spawner.initialize(_rng, _score_mgr, grid_manager, self)

	mole_size = grid_manager.get_mole_size()

	if timer:
		timer.start()
		_game_total_time = timer.wait_time
	else:
		_game_total_time = 60.0

	## Stop automatic spawning from regular game
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	
	## Disconnect from regular spawner script
	if spawn_controller and spawn_controller.is_connected("should_spawn_mole", Callable(self, "_on_should_spawn_mole")):
		spawn_controller.should_spawn_mole.disconnect(_on_should_spawn_mole)

	# create and configure the handler
	_vs = VersusHandler.new()
	# optional: tweak config from the scene inspector if you add the handler as a child node instead
	_vs.spawn_interval = base_spawn_wait_time  # or any value you like
	_vs.spawn_jitter = 0.0
	add_child(_vs)

	# forward press/miss to your existing score logic
	var press_cb := Callable(self, "_vs_on_press")
	var miss_cb := Callable(self, "_vs_on_miss")

	_vs.initialize(
		100,
		_game_total_time,
		grid_manager,
		mole_spawner,
		mole_size,
		possible_moles,
		press_cb,
		miss_cb
	)

func _vs_on_press(points: float, pos: Vector2) -> void:
	_score_mgr.on_press(points)
	_update_score_hud()
	topbar.set_streak(_score_mgr.streak)
	if MatchContext.ws:
		WSHandlers.send_click(MatchContext.ws, MatchContext.player_id, _game_total_time - timer.time_left, pos)
		WSHandlers.send_score(MatchContext.ws, MatchContext.player_id, _score_mgr.score)

func _vs_on_miss(mt: MoleType) -> void:
	_score_mgr.on_miss(mt)
	topbar.set_streak(_score_mgr.streak)
