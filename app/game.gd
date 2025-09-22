extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
var streak: int = 0
@export var timer_path: NodePath = ^"GlobalTimer"
@export var topbar_path: NodePath = NodePath("")  # Assign to the TopBar node in the scene

@onready var timer: Timer = get_node_or_null(timer_path) as Timer
@onready var topbar: Node = get_node_or_null(topbar_path)
@onready var spawn_timer: Timer = $SpawnTimer
@onready var game_over_ui: Control = $GameOver

func _ready():
	# Ensure RNG is seeded once
	randomize()
	# Initialize TopBar, if present
	if topbar:
		if topbar.has_method("set_score"):
			topbar.set_score(score)
		if topbar.has_method("set_streak"):
			topbar.set_streak(streak)
		if topbar.has_method("set_time_left"):
			if timer:
				topbar.set_time_left(timer.time_left)
			else:
				topbar.set_time_left(0.0)

	# Make sure timers are running
	if timer:
		timer.start()
	if spawn_timer:
		spawn_timer.start()
	
func _process(_delta: float) -> void:
	# Update TopBar clock
	if topbar and timer and topbar.has_method("set_time_left"):
		topbar.set_time_left(timer.time_left)
	
func _on_gametimer_timeout() -> void:
	# stop spawning new moles
	if is_instance_valid(spawn_timer):
		spawn_timer.stop()
	# remove all moles
	for m in get_tree().get_nodes_in_group("spawned_moles"):
		if is_instance_valid(m):
			m.queue_free()
	# show game over screen
	game_over_ui.call("show_game_over", score)

func _on_spawntimer_timeout() -> void:
	var mole = mole_scene.instantiate()
	assign_random(mole)
	add_child(mole)
	# track with group for easy removal afterwards
	mole.add_to_group("spawned_moles")

func assign_random(mole: Node2D):
	# RANDOM POSITION
	var spawnX = randf_range(spawn_area.position.x, spawn_area.position.x + spawn_area.size.x)
	var spawnY = randf_range(spawn_area.position.y, spawn_area.position.y + spawn_area.size.y)	
	mole.position = Vector2(spawnX, spawnY)
	
	#RANDOM TYPE
	var chosen_mole: MoleType = possible_moles.pick_random()
	mole.type = chosen_mole
	
	#CONNECT TO PRESSED-SIGNAL
	mole.pressed.connect(_on_mole_pressed)
	if mole.has_signal("missed"):
		mole.missed.connect(_on_mole_missed)
	
func _on_mole_pressed(points:float) -> void:
	score += points
	if topbar and topbar.has_method("set_score"):
		topbar.set_score(score)
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
	elif points < 0.0:
		streak = 0
	if topbar and topbar.has_method("set_streak"):
		topbar.set_streak(streak)

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
		if topbar and topbar.has_method("set_streak"):
			topbar.set_streak(streak)
	
	
