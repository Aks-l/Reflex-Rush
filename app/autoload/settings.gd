extends Node
class_name SettingsSingleton
const CFG_PATH := "user://settings.cfg"

signal style_changed(style: String)
signal cb_mode_changed(mode: String)

var audio := {"master": 1.0, "music": 1.0, "sfx": 1.0}
var ui := {"style": "light", "cb_mode": "none", "haptics": true, "lightning_effects": true}

##Loads settings from file and applies them
func _ready() -> void:
	load_settings()
	apply_all()

##Signals updates for all settings
func apply_all() -> void:
	_apply_audio()
	emit_signal("style_changed", ui.style)
	emit_signal("cb_mode_changed", ui.cb_mode)

##Sets volume based on settings
func _apply_audio() -> void:
	_set_bus_linear("Master", audio.master)
	_set_bus_linear("Music", audio.music)
	_set_bus_linear("SFX", audio.sfx)

##Sets a given audio bus
func _set_bus_linear(bus_name: String, linear: float) -> void:
	var idx := AudioServer.get_bus_index(bus_name)
	if idx != -1:
		var db := linear_to_db(clamp(max(linear, 0.0001), 0.0001, 1.0))
		AudioServer.set_bus_volume_db(idx, db)
		AudioServer.set_bus_mute(idx, linear <= 0.0001)
	else:
		push_warning("failed to get bus_index: " + bus_name + " in ui_manager._set_bus_linear")

##Toggles haptics
func toggle_haptics() -> bool:
	ui.haptics = !ui.haptics
	save_settings()
	return ui.haptics

##Sets a given style
func set_style(new_style: String) -> void:
	ui.style = new_style
	emit_signal("style_changed", ui.style)
	save_settings()

##Sets a given color correction mode
func set_cb_mode(new_mode: String) -> void:
	ui.cb_mode = new_mode
	emit_signal("cb_mode_changed", ui.cb_mode)
	save_settings()

##Cycles through styles
func cycle_style() -> String:
	var order := ["light","dark","retro"]
	set_style(order[(order.find(ui.style) + 1) % order.size()])
	return ui.style

##Vibrates device
func buzz(ms: int = 50) -> void:
	if ui.haptics:
		Input.vibrate_handheld(ms)

##Saves settings to file
func save_settings() -> void:
	var c := ConfigFile.new()
	for k in audio.keys(): c.set_value("audio", k, audio[k])
	for k in ui.keys(): c.set_value("ui", k, ui[k])
	var err: Error = c.save(CFG_PATH)
	if err != OK:
		push_error("error in ui_manager.save_settings: " + str(err))

##Loads settings from file
func load_settings() -> void:
	var c := ConfigFile.new()
	var err := c.load(CFG_PATH)
	if err != OK:
		push_error("error in ui_manager.load_settings: " + str(err))
	for k in audio.keys(): audio[k] = c.get_value("audio", k, audio[k])
	for k in ui.keys(): ui[k] = c.get_value("ui", k, ui[k])
