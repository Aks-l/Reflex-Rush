extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
@onready var score_label: Label = $ScoreCounter
@onready var timer: Timer = $GlobalTimer
@onready var time_label: Label = $TimeLabel
@onready var spawn_timer: Timer = $SpawnTimer
@onready var game_over_ui: Control = $GameOver

func _ready():
	pass
	
func _process(_delta: float) -> void:
	time_label.text = "Time left: %.2f" % timer.time_left
	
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
	
func _on_mole_pressed(points:float) -> void:
	score += points
	score_label.text = "Score: %.2f" % score
	
	
