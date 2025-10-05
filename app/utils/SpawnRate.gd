class_name SpawnRate
extends RefCounted

## "On-fire" meter-based spawn rate multiplier.
## The meter should be a non-negative integer; higher values reduce the multiplier (faster spawns).
static func on_fire_multiplier(meter: int) -> float:
    var ln_base := log(1.75)
    return exp(-ln_base * (float(meter) / 10.0) * 0.7)
