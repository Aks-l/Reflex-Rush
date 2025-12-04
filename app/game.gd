extends Control

const ScoreManager = preload("res://utils/ScoreManager.gd")
const SingleplayerPauseMenu = preload("res://ui/pause_menu/singleplayer_pause_menu.tscn")
const MultiplayerPauseMenu = preload("res://ui/pause_menu/multiplayer_pause_menu.tscn")
const SinglePlayerTopBar = preload("res://ui/top_bar.tscn")
const MultiplayerPlayerTopBar = preload("res://ui/top_bar_mp.tscn")
const LIFETIME_EFFECT_STRENGTH := 0.4 # Lifetime scaling blend for performance/on-fire (0=no effect, 1=full effect).
const GameManager = preload("res://game/gameplay/managers/game_manager.gd")

@export var mole_scene: PackedScene ##Scene for the mole to spawn
@export var spawn_area: Rect2		##Area in which moles can spawn, determines grid dimensions
@export var possible_moles: Array[MoleType] ##Possible moles, used by mole spawner
@export var timer_path: NodePath = ^"GlobalTimer" ##Path to game timer node
 # Assign to the TopBar node in the scene (instanced from res://ui/top_bar.tscn)
@export var base_spawn_wait_time: float = 1.2
@export var is_multiplayer: bool = false  ##If multiplayeer mode, affects pause menu behaviour
@export var game_mode: String = MatchContext.mode
var _game_total_time: int
var _vs: VersusHandler

##Seeded gameplay configuration
@export_group("Seeded Gameplay")
##Enable/disable seeded gameplay
@export var enable_seeded_gameplay: bool = false
##Seed value, 0 to use timestamp
@export var game_seed: int = 0

@onready var http_node := $restapi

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
@onready var EmoteButton: Button = $EmoteButton
@onready var EmoteSelector = $EmoteSelector
@onready var ResvEmote = $CanvasLayer/ResvEmote
@onready var flash_overlay: ColorRect = %FlashOverlay

var _score_mgr: ScoreManager
var _rng := RandomNumberGenerator.new()
var _actual_seed: int = 0
var mole_size: float
var _pause_menu: BasePauseMenu = null
var topbar
var oppscore: int


func _set_seed(_seed:int):
	_rng.seed = _seed

func _ready():
	if is_multiplayer:

		EmoteButton.connect("pressed", EmoteSelector.toggle_visible)
		EmoteButton.visible = true

		# Initialize TopBar via interface (NullTopBar absorbs calls if missing)
		topbar = MultiplayerPlayerTopBar

	else:
		topbar = SinglePlayerTopBar
	
	topbar = topbar.instantiate() as BaseTopBar

	add_child(topbar)

	#Connecting pause menu
	if topbar is TopBar:
		(topbar as TopBar).pause_button_pressed.connect(_on_pause_button_pressed)

		#Initialize score manager
	_score_mgr = ScoreManager.new()

	if MatchContext.mode == "versus":
			versus_game(MatchContext.seed)
			return

	if enable_seeded_gameplay:
		if game_seed == 0:
			_actual_seed = Time.get_ticks_msec()
		else:
			_actual_seed = game_seed
		_rng.seed = _actual_seed
	else:
		_rng.randomize()
		_actual_seed = _rng.seed

	#Load ruleset from settings for singleplayer
	if not multiplayer:
		var settings_ruleset = _load_ruleset_from_settings()
		if settings_ruleset:
			ruleset = settings_ruleset
		elif not ruleset:
			ruleset = load("res://game/gameplay/rulesets/average_ruleset.tres")
			push_warning("No ruleset assigned, using average_ruleset.tres")
		
		var ruleset_display_name = ruleset.ruleset_name if (ruleset and not ruleset.ruleset_name.is_empty()) else "Unnamed"	

	grid_manager.spawn_area = spawn_area
	grid_manager.initialize(ruleset.initial_grid_x, ruleset.initial_grid_y, _rng)
	grid_manager.grid_expanded.connect(_on_grid_expanded)

	spawn_controller.ruleset = ruleset
	spawn_controller.initialize(_rng, _score_mgr)
	spawn_controller.should_spawn_mole.connect(_on_should_spawn_mole)

	mole_spawner.mole_scene = mole_scene
	mole_spawner.possible_moles = possible_moles
	mole_spawner.max_simultaneous_moles = ruleset.max_simultaneous_moles if ruleset else 0
	mole_spawner.initialize(_rng, _score_mgr, grid_manager, self)

	mole_size = grid_manager.get_mole_size()

	if timer:
		# Apply per-ruleset match duration override if present
		GameManager.apply_match_duration(timer, ruleset)
		timer.start()
	if spawn_timer:
		spawn_timer.wait_time = spawn_controller.get_next_spawn_delay()
		spawn_timer.start()

	# Play gameplay music
	SoundManager.play_gameplay_music()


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
		"Average":
			return load("res://game/gameplay/rulesets/average_ruleset.tres")
		"Dynamic":
			return load("res://game/gameplay/rulesets/dynamic_ruleset.tres")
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

				if resp.get("type", null) == "emote" and resp.get("emote_id", null) != null:
					ResvEmote.texture = EmoteHandler.recieve_emote(resp.emote_id)
					await get_tree().create_timer(1.5).timeout
					ResvEmote.texture = null

				if resp.get("type", null) == "score_update":
					oppscore = resp.score
					topbar.set_opp_score(oppscore)
				# Remove mole opponent clicked (versus mode)
				if resp.type == "receive_click":
					_vs.recieve_opponent_click(resp.coordx, resp.coordy, resp.timestamp)
				if resp.type == "ended":
					_on_gametimer_timeout()
				if resp.type == "opponent_resigned":
					_on_opponent_resigned()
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
	
	if is_multiplayer:
		# Show ranked result with win/draw/loss
		game_over_ui.call("show_game_over_ranked", _score_mgr.score, oppscore)
		WSHandlers.end_game(MatchContext.ws)
		MatchContext.ws = WSHandlers.close_connection(MatchContext.ws)
		send_to_leaderboard()
	else:
		game_over_ui.call("show_game_over", _score_mgr.score)
		local_save_game(_score_mgr.score, Globals.username)
		send_to_leaderboard()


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
		WSHandlers.send_score(MatchContext.ws, _score_mgr.score)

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
		"display_name": name, 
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

##Send score to online leaderboard if authenticated
func send_to_leaderboard():
	if not Globals.is_authenticated():
		print("Not logged in, skipping score submission to server")
		return
	
	if Globals.username.is_empty():
		print("Username is empty, skipping score submission")
		return
	
	var mode: String = "singleplayer"
	if is_multiplayer:
		mode = "multiplayer"
	
	var body = {
		"username": Globals.username,
		"mode": mode,
		"value": _score_mgr.score
	}
	print("Sending score to server: ", body)
	http_node.payload_request(Globals.backend_ip + "/scores/", body, HTTPClient.METHOD_POST)


##Response handler for score submission
func _on_restapi_request_done(data: Variant, error: bool) -> void:
	if error:
		print("Score submission failed: ", data)
	else:
		print("Score submission response: ", data)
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
	_actual_seed = seed
	_rng.seed = seed

	grid_manager.spawn_area = spawn_area
	grid_manager.initialize(3, 4, _rng)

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
	
	## Disconnect from regular spawner scriptf
	if spawn_controller and spawn_controller.is_connected("should_spawn_mole", Callable(self, "_on_should_spawn_mole")):
		spawn_controller.should_spawn_mole.disconnect(_on_should_spawn_mole)

	# create and configure the handler
	_vs = VersusHandler.new()
	
	_vs.spawn_interval = base_spawn_wait_time 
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

	# Play gameplay music
	SoundManager.play_gameplay_music()

func _vs_on_press(points: float, pos: Vector2) -> void:
	_score_mgr.on_press(points)
	_update_score_hud()
	topbar.set_streak(_score_mgr.streak)
	if MatchContext.ws:
		WSHandlers.send_click(MatchContext.ws, _game_total_time - timer.time_left, pos)
		WSHandlers.send_score(MatchContext.ws, _score_mgr.score)

func _vs_on_miss(mt: MoleType) -> void:
	_score_mgr.on_miss(mt)
	topbar.set_streak(_score_mgr.streak)

##Called when opponent resigns -> player wins by resignation
func _on_opponent_resigned() -> void:
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	if timer:
		timer.stop()
	for m in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(m):
			m.queue_free()
	game_over_ui.call("show_game_over_resigned", _score_mgr.score)
	MatchContext.ws = WSHandlers.close_connection(MatchContext.ws)

## Flash the screen white briefly (for blue mole lightning effect)
func flash_screen() -> void:
	if not flash_overlay or not Settings.ui.lightning_effects:
		return

	# Start fully opaque white (100%) and fade to transparent (0%)
	flash_overlay.visible = true
	flash_overlay.modulate = Color(1, 1, 1, 1)  # Full white, full opacity

	var tween := create_tween()
	tween.tween_property(flash_overlay, "modulate:a", 0.0, 0.15)
	tween.tween_callback(func(): flash_overlay.visible = false)
