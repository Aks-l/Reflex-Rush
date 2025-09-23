extends Control
class_name BaseTopBar

# Base interface for TopBar-like HUDs. Concrete implementations should extend this.
# This avoids scattered `has_method` and keeps Game decoupled from specific scenes.

# If you add a new HUD, make it extend res://ui/base_top_bar.gd and implement the three methods.
# The TopBar scene remains external and instanced under Game as before, so existing scene wiring works.

func set_score(_value: float) -> void:
    pass

func set_time_left(_seconds: float) -> void:
    pass

func set_streak(_value: int) -> void:
    pass
