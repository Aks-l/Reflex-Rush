extends "res://scripts/gameplay/scoring/BaseScoring.gd"
class_name LinearTimeFractionScoring

func compute_score(mole_type: MoleType, time_left: float, lifetime: float) -> float:
	var denom: float = max(lifetime, 0.0001)
	var frac: float = clampf(time_left / denom, 0.0, 1.0)
	return float(mole_type.points) * frac
