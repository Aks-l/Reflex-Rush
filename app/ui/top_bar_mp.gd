## Same as default top bar, with an added field for the opponent's score
extends TopBar

@onready var opp_score_label_path: NodePath = ^"HBoxContainer/ScoreBox/VBoxContainer/OppScoreCounter"
@onready var opp_score_label: Label = get_node_or_null(opp_score_label_path) as Label

var _opp_score: float = 0.0

## Rewire original score label based on multiplayer setup
func _init() -> void:
	score_label_path = ^"HBoxContainer/ScoreBox/VBoxContainer/ScoreCounter"

## Update label with correct score
func set_opp_score(_opp_score: float) -> void:
	if opp_score_label:
		opp_score_label.text = "Opponent: %d" % int(_opp_score)
