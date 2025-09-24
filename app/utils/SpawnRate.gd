class_name SpawnRate
extends RefCounted

## Computes spawn timing adjustments based on the current streak.
## f(x) = e^(-ln(1.75) * (x/10) * 0.7)
## Returns a multiplier in (0, 1] that decreases with higher streak.
static func multiplier(streak: int) -> float:
    var ln_base := log(1.75)
    return exp(-ln_base * (float(streak) / 10.0) * 0.7)

## Convenience: compute actual wait time from a base wait time and streak.
static func wait_time(base_wait_time: float, streak: int) -> float:
    return base_wait_time * multiplier(streak)
