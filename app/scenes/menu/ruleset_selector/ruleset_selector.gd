extends Control

const RULESETS = ["Calm", "Average", "Intense", "Dynamic"]
const CONFIG_PATH = "user://settings.cfg"

@onready var scroll_container: ScrollContainer = %ScrollContainer
@onready var ruleset_container: VBoxContainer = %RulesetContainer
@onready var back_button: Button = %Back

var generic_button_scene: PackedScene


func _ready() -> void:
	generic_button_scene = load("res://scenes/menu/components/generic_button/generic_button.tscn")
	back_button.pressed.connect(_on_back_pressed)
	_create_buttons()


func _create_buttons() -> void:
	for ruleset_name in RULESETS:
		var btn := generic_button_scene.instantiate() as Button
		btn.text = ruleset_name
		btn.pressed.connect(_on_ruleset_selected.bind(ruleset_name))
		ruleset_container.add_child(btn)


func _on_ruleset_selected(ruleset_name: String) -> void:
	var config := ConfigFile.new()
	config.load(CONFIG_PATH)
	config.set_value("gameplay", "ruleset", ruleset_name)
	config.save(CONFIG_PATH)

	MatchLimiter.record_match(false)
	_start_game()


func _start_game() -> void:
	var game_scene := load("res://scenes/gameplay/game.tscn") as PackedScene
	var game := game_scene.instantiate()
	game.is_multiplayer = false
	get_tree().root.add_child(game)
	if get_tree().current_scene:
		get_tree().current_scene.queue_free()
	get_tree().current_scene = game


func _on_back_pressed() -> void:
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")
