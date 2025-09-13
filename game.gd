extends Control

@export var mole_scene: PackedScene
@export var spawn_area: Rect2

func _ready():
	pass
	
func _on_gametimer_timeout() -> void:
	print("Time's up")

func _on_spawntimer_timeout() -> void:

	var mole = mole_scene.instantiate()

	var spawnX = randf_range(spawn_area.position.x, spawn_area.position.x + spawn_area.size.x)
	var spawnY = randf_range(spawn_area.position.y, spawn_area.position.y + spawn_area.size.y)
	mole.position = Vector2(spawnX, spawnY)
	
	add_child(mole)

	
