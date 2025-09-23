class_name SpawnRate
extends RefCounted

## Computes spawn timing adjustments based on the current streak.
## f(x) = e^(-ln(1.25) * (x/7) * 1.1)
## Returns a multiplier in (0, 1] that decreases with higher streak.
static func multiplier(streak: int) -> float:
    var ln_base := log(1.25)
    return exp(-ln_base * (float(streak) / 7.0) * 1.1)

## Convenience: compute actual wait time from a base wait time and streak.
static func wait_time(base_wait_time: float, streak: int) -> float:
    return base_wait_time * multiplier(streak)
