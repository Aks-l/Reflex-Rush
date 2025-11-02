extends Node
##Manages grid layout and spawn locations
class_name GridManager


signal grid_expanded(new_size: Vector2i)

##Size of spawn area
@export var spawn_area: Rect2 = Rect2(0,110,412,630)

var grid_x: int
var grid_y: int
var spawn_map: Dictionary
var _rng: RandomNumberGenerator

func initialize(initial_x: int, initial_y: int, rng: RandomNumberGenerator) -> void:
	grid_x = initial_x
	grid_y = initial_y
	_rng = rng
	spawn_map = build_spawn_map(grid_x, grid_y)


##Get grid dimensions
func get_grid_dimensions() -> Vector2i:
	return Vector2i(grid_x, grid_y)


##Find new grid coordinates and expand
func expand_grid(new_x: int, new_y: int) -> void:
	grid_x = new_x
	grid_y = new_y

	spawn_map = build_spawn_map(grid_x, grid_y)
	grid_expanded.emit(get_grid_dimensions())


##Build and return spawn map
func build_spawn_map(gx: int, gy: int) -> Dictionary:
	var map := {}
	var locations = _calculate_grid_positions(gx, gy)
	
	for loc in locations:
		map[loc] = false
	
	return map


##Calculate all grid positions for given dimensions
func _calculate_grid_positions(gx: int, gy: int) -> Array[Vector2]:
	var slot_size = Vector2(spawn_area.size.x/gx, spawn_area.size.y/gy)
	var points: Array[Vector2] = []
	points.resize(gx*gy)
	
	var i := 0
	for row in range(gy):
		var y: int = spawn_area.position.y + (row + 0.5)*slot_size.y
		
		for col in range(gx):
			var x: int = spawn_area.position.x + (col + 0.5)*slot_size.x
			points[i] = Vector2(x, y)
			i += 1
	
	return points
	

##Pick and return a free location from spawn locations
func pick_free_location() -> Variant:
	var free_locations: Array[Vector2] = []

	for loc in spawn_map.keys():
		if not spawn_map[loc]:
			free_locations.append(loc)
	
	if free_locations.is_empty():
		return null
	
	var chosen: Vector2 = free_locations[_rng.randi()%free_locations.size()]
	spawn_map[chosen] = true
	
	return chosen


##Mark a location as free
func free_location(location: Vector2) -> void:
	if spawn_map.has(location):
		spawn_map[location] = false


##Get all spawn locations
func get_spawn_locations() -> Array[Vector2]:
	return _calculate_grid_positions(grid_x, grid_y)


##Get slot dimensions as Vector2
func _get_slot_size() -> Vector2:
	return Vector2(spawn_area.size.x/grid_x, spawn_area.size.y/grid_y)


##Calculates and returns mole size
func get_mole_size() -> float:
	var slot_size = _get_slot_size()
	return min(slot_size.x, slot_size.y) * 0.95
