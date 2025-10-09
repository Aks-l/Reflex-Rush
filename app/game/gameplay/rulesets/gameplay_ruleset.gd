class_name GameplayRuleset
extends Resource

##Ruleset class defining gameplay parameters

##Ruleset name
@export_group("Identity")
##Name of ruleset
@export var ruleset_name: String = ""

#Spawn pattern parameters
@export_group("Spawn Pattern")
##Base spawn interval in seconds
@export var base_spawn_interval: float = 1.2

##Enable/disable burst spawning
@export var use_burst_pattern: bool = true

#Burst configuration
##Minimum moles per burst
@export var burst_mole_count_min: int = 3
##Maximum moles per burst
@export var burst_mole_count_max: int = 8
##Burst spawn delay in seconds
@export var burst_spawn_delay: float = 0.15
##Burst chance 0.0-1.0 
@export var burst_probability: float = 0.25  

#Lull configuration
##Minimum lull duration in seconds
@export var lull_duration_min: float = 2.0
##Maximum lull duration in seconds
@export var lull_duration_max: float = 4.0
##Chance of lull occurring 0.0-1.0
@export var lull_probability: float = 0.15

##Normal spawn variance 0.0-1.0 (fraction of base)
@export var normal_spawn_variance: float = 0.4

#Difficulty progression configuration
@export_group("Difficulty Progression")
##Enable/disable difficulty progression
@export var use_difficulty_progression: bool = true

##Difficulty increase interval in seconds
@export var difficulty_increase_interval: float = 20.0

##Difficulty multiplier per step as a fraction 0.0-1.0
@export var spawn_interval_reduction_per_step: float = 0.85

##Minimum spawn interval
@export var min_spawn_interval: float = 0.3

##Maximum moles at a time, 0 means no limit
@export var max_simultaneous_moles: int = 0

#Grid scaling configuration
@export_group("Grid Scaling")
##Enable/disable grid scaling
@export var use_grid_scaling: bool = true

##Starting grid size
@export var initial_grid_x: int = 4
@export var initial_grid_y: int = 5

##Grid expansion stages: [time_seconds, new_x, new_y]
##Example: [[30, 5, 6], [60, 6, 7]] means:
##  - At 30s, expand to 5x6
##  - At 60s, expand to 6x7
@export var grid_expansion_stages: Array[Dictionary] = [
	{"time": 30.0, "grid_x": 5, "grid_y": 6},
	{"time": 60.0, "grid_x": 6, "grid_y": 7},
	{"time": 90.0, "grid_x": 7, "grid_y": 8},
]

##Calculate and return next spawn delay
##Based on rng, and provided ruleset
func get_next_spawn_delay(rng: RandomNumberGenerator = null) -> float:
	if not rng:
		rng = RandomNumberGenerator.new()
		rng.randomize()
	
	if not use_burst_pattern:
		return base_spawn_interval
	
	var roll = rng.randf()

	#If lull
	if roll < lull_probability:
		return rng.randf_range(lull_duration_min, lull_duration_max)
	
	#If variance
	#TODO: calculate variance only once per spawn cycle, not every call
	var variance_amount = base_spawn_interval * normal_spawn_variance
	return base_spawn_interval + rng.randf_range(-variance_amount, variance_amount)

##Check if the next spawn should be a burst
func should_trigger_burst(rng: RandomNumberGenerator = null) -> bool:
	if not use_burst_pattern:
		return false
	
	if not rng:
		rng = RandomNumberGenerator.new()
		rng.randomize()
	
	return rng.randf() < burst_probability

##Get burst parameters
func get_burst_parameters(rng: RandomNumberGenerator = null) -> Dictionary:
	if not rng:
		rng = RandomNumberGenerator.new()
		rng.randomize()
	
	return {
		"mole_count": rng.randi_range(burst_mole_count_min, burst_mole_count_max),
		"spawn_delay": burst_spawn_delay
	}

##Calculate and return difficulty multiplier for elapsed time
func get_difficulty_multiplier(elapsed_time: float) -> float:
	if not use_difficulty_progression:
		return 1.0
	
	var steps = floor(elapsed_time / difficulty_increase_interval)
	var multiplier = pow(spawn_interval_reduction_per_step, steps)
	return max(multiplier, min_spawn_interval / base_spawn_interval)

##Get grid dimensions for current time
func get_grid_for_time(elapsed_time: float) -> Vector2i:
	if not use_grid_scaling:
		return Vector2i(initial_grid_x, initial_grid_y)
	
	var current_x = initial_grid_x
	var current_y = initial_grid_y
	
	#Check each expansion stage
	#TODO: maybe only check stages once per second, not every call
	for stage in grid_expansion_stages:
		if elapsed_time >= stage.get("time", 0.0):
			current_x = stage.get("grid_x", current_x)
			current_y = stage.get("grid_y", current_y)
	
	return Vector2i(current_x, current_y)

##Check if grid should be expanded at current time
func should_expand_grid(elapsed_time: float, current_grid: Vector2i) -> bool:
	if not use_grid_scaling:
		return false
	
	var target_grid = get_grid_for_time(elapsed_time)
	return target_grid.x != current_grid.x or target_grid.y != current_grid.y
