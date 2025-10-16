extends TopBar

@onready var opp_score_label_path: NodePath = ^"HBoxContainer/ScoreBox/VBoxContainer/OppScoreCounter"
@onready var opp_score_label: Label = get_node_or_null(opp_score_label_path) as Label

var _opp_score: float = 0.0

func _init() -> void:
	## Rewire original score label based on multiplayer setup
	score_label_path = ^"HBoxContainer/ScoreBox/VBoxContainer/ScoreCounter"
	
	
func set_opp_score(value: float) -> void:
	_opp_score = value
	print("almost works")
	if opp_score_label:
		print("it works")
		opp_score_label.text = "Score: %d" % int(_opp_score)
