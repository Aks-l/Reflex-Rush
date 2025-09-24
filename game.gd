extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2
@export var possible_moles: Array[MoleType]

var score: float = 0
@onready var score_label: Label = $ScoreCounter
@onready var timer: Timer = $GlobalTimer
@onready var time_label: Label = $TimeLabel

var GRID_X: int = 10
var GRID_Y: int = 10
var spawn_locations: Array[Vector2]
var mole_size: int

func _ready():
	spawn_locations = get_spawn_locations(GRID_X, GRID_Y)
	mole_size = get_mole_size(GRID_X, GRID_Y)
	
func _process(_delta: float) -> void:
	time_label.text = "Time left: %.2f" % timer.time_left
	
func _on_gametimer_timeout() -> void:
	print("Time's up")

func _on_spawntimer_timeout() -> void:
	var mole = mole_scene.instantiate()
	assign_random(mole)
	add_child(mole)
		
	#SET SIZE
	mole.set_size(mole_size)


func assign_random(mole: Node2D):
	# RANDOM POSITION
	var target: Vector2 = spawn_locations.pick_random()
	mole.global_position = target

	#RANDOM TYPE
	var chosen_mole: MoleType = possible_moles.pick_random()
	mole.type = chosen_mole


	#CONNECT TO PRESSED-SIGNAL
	mole.pressed.connect(_on_mole_pressed)
	
func _on_mole_pressed(points:float) -> void:
	score += points
	score_label.text = "Score: %.2f" % score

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
