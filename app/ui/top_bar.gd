extends "res://ui/base_top_bar.gd"
class_name TopBar

@export var score_label_path: NodePath = ^"HBoxContainer/ScoreBox/ScoreCounter"
@export var time_label_path: NodePath = ^"HBoxContainer/TimeBox/TimeLabel"
@export var streak_label_path: NodePath = ^"HBoxContainer/StreakBox/StreakLabel"

@onready var score_label: Label = get_node_or_null(score_label_path) as Label
@onready var time_label: Label = get_node_or_null(time_label_path) as Label
@onready var streak_label: Label = get_node_or_null(streak_label_path) as Label

var _score: float = 0.0
var _streak: int = 0
var _time_left: float = 0.0

func _ready():
	_refresh()

func set_score(value: float) -> void:
	_score = value
	if score_label:
		score_label.text = "Score: %.2f" % _score

func add_score(delta: float) -> void:
	set_score(_score + delta)

func set_time_left(seconds: float) -> void:
	_time_left = max(seconds, 0.0)
	if time_label:
		time_label.text = "Time left: %.1f" % _time_left

func set_streak(value: int) -> void:
	_streak = max(value, 0)
	if streak_label:
		streak_label.text = "Streak: %d" % _streak

func inc_streak() -> void:
	set_streak(_streak + 1)

func reset_streak() -> void:
	set_streak(0)

func _refresh() -> void:
	if score_label:
		score_label.text = "Score: %.2f" % _score
	if time_label:
		time_label.text = "Time left: %.1f" % _time_left
	if streak_label:
		streak_label.text = "Streak: %d" % _streak
	
