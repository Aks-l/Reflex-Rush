extends Resource
class_name ScoringStrategy

## Interface for calculating score for a mole hit.
## Implementations can consider time left, mole type, combos, etc.
func compute_score(_mole_type: MoleType, _time_left: float, _lifetime: float) -> float:
    return 0.0
