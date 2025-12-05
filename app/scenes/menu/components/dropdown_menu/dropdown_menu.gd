extends Control

##Dropdown menu with styled buttons

signal option_selected(index: int)

@export var button_scene: PackedScene
@export var options: Array[String] = []
@export var default_index: int = 0
@export var option_spacing: int = 5
@export var dropdown_button_path: NodePath = NodePath("")
@export var dropdown_font_size: int = 24

var main_button: Button
var popup_panel: PopupPanel
var dropdown_container: VBoxContainer
var is_open: bool = false
var current_index: int = 0

##Sets up signalling
func _ready() -> void:
	current_index = default_index
	
	if has_node(dropdown_button_path):
		main_button = get_node(dropdown_button_path) as Button
	elif get_child_count() > 0 and get_child(0) is Button:
		main_button = get_child(0) as Button
	
	if main_button:
		main_button.pressed.connect(_on_main_button_pressed)
	
	popup_panel = PopupPanel.new()
	popup_panel.popup_hide.connect(_on_popup_hide)
	get_tree().root.add_child(popup_panel)

##Setup dropdown with options
func setup(option_list: Array, new_default_index: int = 0) -> void:
	options.clear()
	for opt in option_list:
		if opt is String:
			options.append(opt)
	current_index = new_default_index

##Toggle dropdown
func _on_main_button_pressed() -> void:
	if is_open:
		close_dropdown()
	else:
		open_dropdown()

##Opens dropdown and populates it with provided options
func open_dropdown() -> void:
	if is_open or options.is_empty() or not popup_panel:
		return
	
	is_open = true
	
	#Clear any existing children in popup
	for child in popup_panel.get_children():
		child.queue_free()
	
	#Create container for options
	dropdown_container = VBoxContainer.new()
	dropdown_container.add_theme_constant_override("separation", option_spacing)
	popup_panel.add_child(dropdown_container)
	
	#Create button for each option
	for i in range(options.size()):
		var option_btn: Button
		
		if button_scene:
			option_btn = button_scene.instantiate() as Button
		else:
			option_btn = Button.new()
			#Copy theme from main button
			if main_button.theme:
				option_btn.theme = main_button.theme
		
		#Setup sub-buttons
		option_btn.text = options[i]
		option_btn.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		option_btn.add_theme_font_size_override("font_size", dropdown_font_size)
		option_btn.modulate = Color(0.95, 0.95, 0.95, 1.0)
		
		#Mark current with 'X'
		if i == current_index:
			option_btn.text = "X " + option_btn.text
		
		option_btn.pressed.connect(_on_option_selected.bind(i))
		dropdown_container.add_child(option_btn)
	
	#Move dropdown below "main_button"
	await get_tree().process_frame  #Waits to ensure order is correct
	var button_global_pos = main_button.global_position
	var button_bottom_left = button_global_pos + Vector2(0, main_button.size.y + option_spacing)
	
	#Calculate required width based on content
	var required_width = main_button.size.x
	for child in dropdown_container.get_children():
		if child is Button:
			child.reset_size()
			required_width = max(required_width, child.size.x)
	
	#Center dropdown horizontally with main button
	var center_offset = (main_button.size.x - required_width) / 2.0
	var centered_position = button_bottom_left + Vector2(center_offset, 0)
	
	popup_panel.popup(Rect2i(centered_position, Vector2i(required_width, 0)))

##Close dropdown and hide subbuttons
func close_dropdown() -> void:
	if not is_open:
		return
	
	is_open = false
	
	if popup_panel:
		popup_panel.hide()

##Handle option selection
func _on_option_selected(index: int) -> void:
	current_index = index
	option_selected.emit(index)
	close_dropdown()

##Handle popup hiding
func _on_popup_hide() -> void:
	is_open = false
	if dropdown_container:
		dropdown_container.queue_free()
		dropdown_container = null

##Update current option and close if open
func set_selected_index(index: int) -> void:
	current_index = clamp(index, 0, options.size() - 1)
	
	if is_open:
		close_dropdown()
