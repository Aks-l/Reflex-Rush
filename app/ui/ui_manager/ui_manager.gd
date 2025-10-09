extends CanvasLayer
@onready var tint: ColorRect = $Tint
@onready var filter: ColorRect = $ColorFilter

##Sets up UIManager signalling and disables inputs handling
func _ready() -> void:
	if tint: tint.mouse_filter = Control.MOUSE_FILTER_IGNORE
	if filter: filter.mouse_filter = Control.MOUSE_FILTER_IGNORE

	Settings.style_changed.connect(_on_style_changed)
	Settings.cb_mode_changed.connect(_on_cb_mode_changed)

	_on_style_changed(Settings.ui.style)
	_on_cb_mode_changed(Settings.ui.cb_mode)

##Updates tint to change colors
func _on_style_changed(style: String) -> void:
	if tint == null: return
	#TODO: Update with non-test styles
	match style:
		"light": tint.color = Color(1, 1, 1, 0.0)          # transparent
		"dark": tint.color = Color(0, 0, 0, 0.28)          # soft dark wash
		"retro": tint.color = Color(0.12, 0.25, 0.12, 0.22)# greenish wash

##Updates shadermode to adapt colors for a given colorblindness
func _on_cb_mode_changed(mode_str: String) -> void:
	if filter == null: return
	var mat := filter.material as ShaderMaterial
	if mat == null: return
	var map := {"none": 0, "protanopia": 1, "deuteranopia": 2, "tritanopia": 3}
	mat.set_shader_parameter("mode", map.get(mode_str, 0))
