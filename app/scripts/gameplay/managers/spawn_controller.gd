extends Node
class_name SpawnController

##Controls spawn timing and grid expansion based on ruleset

signal should_spawn_mole()

##Ruleset used for spawning logic
@export var ruleset: GameplayRuleset

var _rng: RandomNumberGenerator
var _start_time: float = 0.0
var _burst_active: bool = false
var _burst_remaining: int = 0
var _score_mgr: RefCounted

func initialize(rng: RandomNumberGenerator, score_mgr: RefCounted) -> void:
	_rng = rng
	_score_mgr = score_mgr
	_start_time = Time.get_ticks_msec()/1000.0


##Get elapsed time since game start
func get_elapsed_time() -> float:
	return (Time.get_ticks_msec()/1000.0) - _start_time


##Calculate spawn delay with difficulty and score multipliers
func _calculate_adjusted_delay(base_delay: float) -> float:
	var difficulty = ruleset.get_difficulty_multiplier(get_elapsed_time())
	var score_mult = _score_mgr.spawn_rate_multiplier()

	return base_delay*difficulty*score_mult


##Calculate next spawn delay with difficulty multiplier
func get_next_spawn_delay() -> float:
	# If dynamic lull is enabled, compute lull probability from active moles and apply here.
	if ruleset and ruleset.use_dynamic_lull_probability:
		var active := get_tree().get_nodes_in_group("spawned_moles").size()
		var lull_prob := ruleset.compute_lull_probability(active)
		if _rng.randf() < lull_prob:
			var lull_dur := _rng.randf_range(ruleset.lull_duration_min, ruleset.lull_duration_max)
			return _calculate_adjusted_delay(lull_dur)
		# Otherwise, get the delay ignoring lull to keep cadence consistent
		var base_no_lull := ruleset.get_next_spawn_delay_ignoring_lull(_rng)
		return _calculate_adjusted_delay(base_no_lull)

	# Default behavior (fixed lull handled within ruleset)
	var base = ruleset.get_next_spawn_delay(_rng)
	return _calculate_adjusted_delay(base)


##Handle burst spawn and return next delay
func _handle_burst_spawn(delay: float) -> float:
	should_spawn_mole.emit()
	_burst_remaining -= 1
	
	if _burst_remaining > 0:
		return delay
	else:
		_burst_active = false
		return get_next_spawn_delay()


##Handle spawn timer timeout, returns wait time for next spawn
func on_spawn_timer_timeout() -> float:
	if _burst_active:
		return _handle_burst_spawn(ruleset.burst_spawn_delay)
	
	if ruleset.should_trigger_burst(_rng):
		var burst = ruleset.get_burst_parameters(_rng)
		_burst_active = true
		_burst_remaining = burst.mole_count
		return _handle_burst_spawn(burst.spawn_delay)
	
	should_spawn_mole.emit()
	return get_next_spawn_delay()


##Check if grid should expand based on elapsed time
func check_grid_expansion(current_grid: Vector2i) -> Variant:
	if not ruleset or not ruleset.use_grid_scaling:
		return null
	
	var target = ruleset.get_grid_for_time(get_elapsed_time())
	
	if target != current_grid:
		return target

	return null


##Calculate spawn timer wait time based on difficulty and score
func get_spawn_wait_time() -> float:
	return _calculate_adjusted_delay(ruleset.base_spawn_interval)
