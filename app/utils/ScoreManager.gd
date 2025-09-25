class_name ScoreManager
extends RefCounted

## Scoring/state manager: score, streak, on-fire, and derived multipliers.
var score: float = 0.0
var streak: int = 0
var on_fire: int = 0
var _potential_max_score: float = 0.0
var _performance_modifier: float = 0.0
@export var _penalty_hit_negative: int = 20 # Penalty for hitting a negative-point mole
@export var _penalty_miss_positive: int = 6  # Penalty for missing a positive-point mole

func configure(penalty_hit_negative: int, penalty_miss_positive: int) -> void:
    _penalty_hit_negative = penalty_hit_negative
    _penalty_miss_positive = penalty_miss_positive

## Register potential when spawning positive moles (for performance ratio)
func register_potential(mole_type: MoleType) -> void:
    if mole_type and mole_type.points > 0:
        _potential_max_score += float(mole_type.points)
        _recompute_performance()

## Update on hit; points may be negative for “bad” moles
func on_press(points: float) -> void:
    score += points
    if points > 0.0:
        streak += 1
        on_fire += 1
    elif points < 0.0:
        streak = 0
        on_fire = max(on_fire - _penalty_hit_negative, 0)
    _recompute_performance()

## Update on miss; only positive moles impact streak/on-fire from a miss
func on_miss(mole_type: MoleType) -> void:
    if mole_type and mole_type.points > 0:
        streak = 0
        on_fire = max(on_fire - _penalty_miss_positive, 0)
    _recompute_performance()

## Spawn rate multiplier from on-fire meter
func spawn_rate_multiplier() -> float:
    return SpawnRate.on_fire_multiplier(on_fire)

## Lifetime multiplier; strength in [0,1] blends towards perf * on-fire
func lifetime_multiplier(strength: float) -> float:
    var perf_mult: float = _performance_modifier if _performance_modifier > 0.0 else 1.0
    var fire_mult: float = SpawnRate.on_fire_multiplier(on_fire)
    var combined_mult: float = perf_mult * fire_mult
    return lerp(1.0, combined_mult, strength)

func _recompute_performance() -> void:
    var max_score: float = max(_potential_max_score, 0.0001) # Avoid div by zero
    var ratio: float = clampf(score / max_score, 0.0, 1.0) #  performance is always between 0 and 1. 
    _performance_modifier = PerformanceModifier.compute(ratio)
