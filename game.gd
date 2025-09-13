extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2

var moleTypes = ["RED", "BLUE"]
var mole_sprites = {
	"RED": preload("res://moleRED.png"),
	"BLUE": preload("res://moleBLUE.png")
}

func _ready():
	pass
	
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
	var color = moleTypes[randi() % moleTypes.size()]
	mole.get_node("Sprite2D").texture = mole_sprites[color]
	
	
