extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
var streak: int = 0
@export var score_label_path: NodePath = ^"HBoxContainer/ScoreBox/ScoreCounter"
@export var time_label_path: NodePath = ^"HBoxContainer/TimeBox/TimeLabel"
@export var streak_label_path: NodePath = ^"HBoxContainer/StreakBox/StreakLabel"
@export var timer_path: NodePath = ^"GlobalTimer"

@onready var score_label: Label = get_node_or_null(score_label_path) as Label
@onready var timer: Timer = get_node_or_null(timer_path) as Timer
@onready var time_label: Label = get_node_or_null(time_label_path) as Label
@onready var streak_label: Label = get_node_or_null(streak_label_path) as Label

func _ready():
	# Initialize UI safely in case nodes were moved or renamed
	if score_label:
		score_label.text = "Score: %.2f" % score
	if time_label and timer:
		time_label.text = "Time left: %.1f" % timer.time_left
	elif time_label:
		time_label.text = "Time left: --"
	if streak_label:
		streak_label.text = "Streak: %d" % streak
	
func _process(_delta: float) -> void:
	# Guard against nulls if the scene hierarchy changes
	if time_label and timer:
		time_label.text = "Time left: %.1f" % timer.time_left
	
func _on_gametimer_timeout() -> void:
	print("Time's up")

func _on_spawntimer_timeout() -> void:
	var mole = mole_scene.instantiate()
	assign_random(mole)
	add_child(mole)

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
	score_label.text = "Score: %.2f" % score
	# Streak logic: RED gives positive points -> increment; BLUE gives negative -> reset
	if points > 0.0:
		streak += 1
	elif points < 0.0:
		streak = 0
	if streak_label:
		streak_label.text = "Streak: %d" % streak

func _on_mole_missed(mole_type: MoleType) -> void:
	# If a RED mole (positive points) times out, streak resets
	if mole_type and mole_type.points > 0:
		streak = 0
		if streak_label:
			streak_label.text = "Streak: %d" % streak
	
	
