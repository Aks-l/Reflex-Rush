class_name GameManager
extends RefCounted

## Applies ruleset-specific overrides to the game, minimally scoped.
## Currently only sets match duration if the ruleset provides a positive value.
static func apply_match_duration(timer: Timer, ruleset: GameplayRuleset) -> void:
    if timer == null or ruleset == null:
        return
    if ruleset.match_duration_sec > 0.0:
        timer.wait_time = ruleset.match_duration_sec
