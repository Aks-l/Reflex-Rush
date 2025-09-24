class_name SpawnRate
extends RefCounted

## Computes spawn timing adjustments based on the current streak.
## f(x) = e^(-ln(1.5) * (x/10) * 0.4)
## Returns a multiplier in (0, 1] that decreases with higher streak.
static func multiplier(streak: int) -> float:
    var ln_base := log(1.5)
    return exp(-ln_base * (float(streak) / 10.0) * 0.4)

## Convenience: compute actual wait time from a base wait time and streak.
static func wait_time(base_wait_time: float, streak: int) -> float:
    return base_wait_time * multiplier(streak)

## "On-fire" meter variant of the multiplier, using the similar decay form but driven by a meter value.
## The meter should be a non-negative integer; higher values reduce the multiplier.
## Example: meter increases on positive actions and decreases (but does not fully reset) on mistakes.
static func on_fire_multiplier(meter: int) -> float:
    var ln_base := log(1.75)
    return exp(-ln_base * (float(meter) / 10.0) * 0.7)
