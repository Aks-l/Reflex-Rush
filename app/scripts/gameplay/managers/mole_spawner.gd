extends Node
class_name MoleSpawner

##Spawns moles at random free locations on the grid based on ruleset

const LIFETIME_EFFECT_STRENGTH := 0.4

##Mole scene
@export var mole_scene: PackedScene
##Possible mole types to spawn
@export var possible_moles: Array[MoleType]
##Maximum simultaneous moles allowed (0 = no cap)
@export var max_simultaneous_moles: int = 0

var _rng: RandomNumberGenerator
var _score_mgr: RefCounted
var _grid_mgr: GridManager
var _game_node: Node

func initialize(rng: RandomNumberGenerator, score_mgr: RefCounted, grid_mgr: GridManager, game: Node) -> void:
	_rng = rng
	_score_mgr = score_mgr
	_grid_mgr = grid_mgr
	_game_node = game


##Spawn a mole at a random free location
func spawn_mole(size: float, on_pressed: Callable, on_missed: Callable) -> Node2D:
	# Enforce cap if configured
	if max_simultaneous_moles > 0:
		var current := get_tree().get_nodes_in_group("spawned_moles").size()
		if current >= max_simultaneous_moles:
			return null

	var mole = mole_scene.instantiate()

	if not _assign_mole(mole):
		mole.queue_free()
		return null

	_game_node.add_child(mole)
	mole.set_size(size)
	mole.add_to_group("spawned_moles")
	mole.pressed.connect(on_pressed)
	mole.missed.connect(on_missed)
	
	return mole


##Assign position and mole type
func _assign_mole(mole: Node2D) -> bool:
	var target: Vector2 = _grid_mgr.pick_free_location()
	
	if target == null:
		return false

	mole.position = target
	mole.occupying = target

	#Free when removed
	mole.connect("tree_exited", func():
		_grid_mgr.free_location(target)
	)

	if possible_moles.is_empty():
		push_warning("possible_moles is empty; spawned mole has no type.")
		return true
	
	var mole_type = possible_moles[_rng.randi()%possible_moles.size()]
	mole.type = mole_type
	_score_mgr.register_potential(mole_type)

	if mole_type.lifetime > 0.0:
		var mult = _score_mgr.lifetime_multiplier(LIFETIME_EFFECT_STRENGTH)
		mole.lifetime = mole_type.lifetime*mult

	return true

## Spawn mole with non-random values
func spawn_mole_at(pos: Vector2, size: float, mole_type: MoleType, on_pressed: Callable, on_missed: Callable) -> Node2D:
	var mole := mole_scene.instantiate()

	mole.position = pos
	mole.occupying = pos
	mole.type = mole_type

	_game_node.add_child(mole)
	mole.set_size(size)
	mole.add_to_group("spawned_moles")

	mole.pressed.connect(on_pressed)
	mole.missed.connect(on_missed)

	mole.connect("tree_exited", func():
		_grid_mgr.free_location(pos)
	)

	return mole
