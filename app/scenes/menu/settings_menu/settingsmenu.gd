extends PanelContainer

@onready var s: SettingsSingleton = Settings

#Audio
@onready var master := %MasterSlider as HSlider
@onready var music  := %MusicSlider  as HSlider
@onready var sfx    := %SFXSlider    as HSlider

#Style
@onready var style_btn 		:= %StyleButton as Button
@onready var cb_dropdown 	:= %CBDropdown
@onready var haptics   		:= %HapticsCheck as CheckBox
@onready var lightning_effects := %LightningEffectsCheck as CheckBox

#Misc buttons
@onready var reset_btn := %ResetButton as Button
@onready var close_btn := %CloseButton as Button


const AUDIO_SLIDERS := {
	"master": 	"master",
	"music": 	"music",
	"sfx": 		"sfx"
}


##Initializes menu and sets up signalling for input management
func _ready() -> void:
	await get_tree().process_frame
	
	_connect_audio_signals()
	_connect_style_signals()
	_connect_cb_dropdown()
	_connect_action_signals()
	_refresh_from_settings()


##Connect colorblind dropdown signal
func _connect_cb_dropdown() -> void:
	cb_dropdown.option_selected.connect(_on_cb_dropdown_selected)
	cb_dropdown.set_selected_index(_get_cb_index(s.ui.cb_mode))


##Connect all audio slider signals for live preview and save on release
func _connect_audio_signals() -> void:
	for key in AUDIO_SLIDERS:
		var slider := _get_slider(key)
		slider.gui_input.connect(_on_slider_gui_input.bind(slider, key))
		slider.value_changed.connect(func(v): _apply_audio_live(key, v))


##Connect Style signas (style, colorblind, haptics)
func _connect_style_signals() -> void:
	style_btn.pressed.connect(_on_style_pressed)
	haptics.toggled.connect(_on_haptics_toggled)
	lightning_effects.toggled.connect(_on_lightning_effects_toggled)


##Connect action button signals (reset, close)
func _connect_action_signals() -> void:
	reset_btn.pressed.connect(_on_reset_pressed)
	close_btn.pressed.connect(_on_close_pressed)


##Sync all UI controls with current settings values
func _refresh_from_settings() -> void:
	#Audio sliders
	master.value = s.audio.master
	music.value  = s.audio.music
	sfx.value    = s.audio.sfx
	
	#UI controls
	style_btn.text = _format_style_label(s.ui.style)
	haptics.button_pressed = s.ui.haptics
	lightning_effects.button_pressed = s.ui.lightning_effects


##Get index for colorblind mode
func _get_cb_index(mode: String) -> int:
	match mode:
		"normal":		return 0
		"protanopia":	return 1
		"deuteranopia":	return 2
		"tritanopia": 	return 3
		_:				return 0


##Get slider node by audio key
func _get_slider(key: String) -> HSlider:
	match key:
		"master":	return master
		"music":	return music
		"sfx":		return sfx
		_: push_error("Unknown slider key: " + key)
	return master


##Apply audio changes in real-time without saving (for preview during drag)
func _apply_audio_live(key: String, value: float) -> void:
	s.audio[key] = clamp(value, 0.0, 1.0)
	s._apply_audio()


##Save audio settings when user releases the slider (mouse or touch)
func _on_slider_gui_input(event: InputEvent, slider: HSlider, key: String) -> void:
	var is_mouse_release :bool = event is InputEventMouseButton and not event.pressed and event.button_index == MOUSE_BUTTON_LEFT
	var is_touch_release :bool = event is InputEventScreenTouch and not event.pressed
	
	if is_mouse_release or is_touch_release:
		_commit_audio(slider, key)


##Finalize audio change: update, apply, save, and provide haptic feedback
func _commit_audio(slider: HSlider, key: String) -> void:
	s.audio[key] = slider.value
	s._apply_audio()
	s.save_settings()
	s.buzz()


##Cycle to next visual style
func _on_style_pressed() -> void:
	var new_style := s.cycle_style()
	style_btn.text = _format_style_label(new_style)
	s.buzz()


##Handle colorblind dropdown selection
func _on_cb_dropdown_selected(index: int) -> void:
	var modes := ["none", "protanopia", "deuteranopia", "tritanopia"]
	s.set_cb_mode(modes[index])
	cb_dropdown.set_selected_index(index)
	s.buzz(100)



##Format style value for display
func _format_style_label(style: String) -> String:
	match style:
		"light":	return "Style: Light"
		"dark":		return "Style: Dark"
		"retro":	return "Style: Retro"
		_:			return "Style: " + style.capitalize()


##Handle haptics checkbox toggle
func _on_haptics_toggled(enabled: bool) -> void:
	s.ui.haptics = enabled
	s.save_settings()
	if enabled:
		s.buzz()


##Handle lightning effects checkbox toggle
func _on_lightning_effects_toggled(enabled: bool) -> void:
	s.ui.lightning_effects = enabled
	s.save_settings()
	s.buzz()


##Reset all settings to default values
func _on_reset_pressed() -> void:
	s.audio = { "master": 1.0, "music": 1.0, "sfx": 1.0 }
	s.ui = { "style": "light", "cb_mode": "none", "haptics": true, "lightning_effects": true }
	_refresh_from_settings()
	s.apply_all()
	s.save_settings()
	s.buzz(30)


##Close settings menu and return to main menu
##Note: Deferred for android stability
func _on_close_pressed() -> void:
	call_deferred("_change_to_main_menu")


##Return to mainmenu
func _change_to_main_menu() -> void:
	s.save_settings()
	get_tree().change_scene_to_file("res://scenes/menu/main_menu/mainmenu.tscn")
