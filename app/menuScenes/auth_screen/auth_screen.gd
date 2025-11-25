extends Control

#Node references Login
@onready var username_input = $VBoxContainer/TabContainer/Login/VBoxContainer/username_input
@onready var password_input = $VBoxContainer/TabContainer/Login/VBoxContainer/password_input
@onready var login_button = $VBoxContainer/TabContainer/Login/VBoxContainer/login_button
@onready var login_error_label = $VBoxContainer/TabContainer/Login/VBoxContainer/login_error_label

#Node references Register
@onready var register_username_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_username_input
@onready var register_email_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_email_input
@onready var register_displayname_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_displayname_input
@onready var register_country_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_country_input
@onready var register_password_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_password_input
@onready var register_confirm_input = $VBoxContainer/TabContainer/Register/VBoxContainer/register_confirm_input
@onready var register_button = $VBoxContainer/TabContainer/Register/VBoxContainer/register_button
@onready var register_error_label = $VBoxContainer/TabContainer/Register/VBoxContainer/register_error_label
@onready var close_button = get_node_or_null("CloseButton")

func _ready():
	#Connect button signals
	login_button.pressed.connect(_on_login_pressed)
	register_button.pressed.connect(_on_register_pressed)
	
	if close_button:
		close_button.pressed.connect(_on_close_pressed)

func _on_close_pressed() -> void:
	queue_free()

##Handle login button press
func _on_login_pressed():
	login_error_label.text = ""
	
	var username = username_input.text.strip_edges()
	var password = password_input.text
	
	if username.is_empty() or password.is_empty():
		login_error_label.text = "Username and password required"
		return
	
	#Disable button during request
	login_button.disabled = true
	login_button.text = "Logging in..."
	
	var http_request = HTTPRequest.new()
	add_child(http_request)
	http_request.request_completed.connect(_on_login_completed)
	
	var body = JSON.stringify({
		"username": username,
		"password": password
	})
	
	var headers = ["Content-Type: application/json"]
	var error = http_request.request(Globals.backend_ip + "/auth/login", headers, HTTPClient.METHOD_POST, body)
	
	if error != OK:
		login_error_label.text = "Failed to connect to server"
		login_button.disabled = false
		login_button.text = "Login"
		http_request.queue_free()

##Handle login response
func _on_login_completed(result, response_code, headers, body):
	var http_request = get_node(^"HTTPRequest")
	http_request.queue_free()

	#Disable button during request
	login_button.disabled = false
	login_button.text = "Login"
	
	if response_code == 200:
		var json = JSON.parse_string(body.get_string_from_utf8())
		if json:
			#Store session token and user info
			Globals.session_token = json.get("sessionToken", "")
			Globals.refresh_token = json.get("refreshToken", "")
			Globals.username = json.get("username", "")
			Globals.is_admin = json.get("isAdmin", false)
			Globals.session_expires_at = json.get("sessionExpiresAt", 0)
			Globals.refresh_expires_at = json.get("refreshExpiresAt", 0)
			
			print("Login successful! User: ", Globals.username)
			
			#Navigate to main menu
			get_tree().change_scene_to_file("res://menuScenes/main_menu/main_menu.tscn")
		else:
			login_error_label.text = "Invalid response from server"
	else:
		var error_message = "Login failed"
		var json = JSON.parse_string(body.get_string_from_utf8())
		if json and json.has("error"):
			error_message = json["error"]
		login_error_label.text = error_message

##Handle register button press
func _on_register_pressed():
	register_error_label.text = ""
	
	var username = register_username_input.text.strip_edges()
	var email = register_email_input.text.strip_edges()
	var display_name = register_displayname_input.text.strip_edges()
	var country_code = register_country_input.text.strip_edges().to_upper()
	var password = register_password_input.text
	var confirm = register_confirm_input.text
	
	# Validation
	if username.is_empty():
		register_error_label.text = "Username required"
		return
	
	if username.length() < 8:
		register_error_label.text = "Username must be at least 8 characters"
		return
	
	if username.length() > 12:
		register_error_label.text = "Username max 12 characters"
		return
	
	if email.is_empty():
		register_error_label.text = "Email required"
		return
	
	if not email.contains("@"):
		register_error_label.text = "Invalid email format"
		return
	
	if display_name.is_empty():
		register_error_label.text = "Display name required"
		return
	
	if display_name.length() < 8:
		register_error_label.text = "Display name must be at least 8 characters"
		return
	
	if display_name.length() > 12:
		register_error_label.text = "Display name max 12 characters"
		return
	
	if country_code.length() != 2:
		register_error_label.text = "Country code must be 2 letters"
		return
	
	if password.length() < 8:
		register_error_label.text = "Password must be at least 8 characters"
		return
	
	if password.length() > 40:
		register_error_label.text = "Password max 40 characters"
		return
	
	if password != confirm:
		register_error_label.text = "Passwords do not match"
		return
	
	#Disable button during request
	register_button.disabled = true
	register_button.text = "Registering..."
	
	#Make registration request
	var http_request = HTTPRequest.new()
	add_child(http_request)
	http_request.request_completed.connect(_on_register_completed)
	
	var body = JSON.stringify({
		"username": username,
		"email": email,
		"display_name": display_name,
		"country_code": country_code,
		"password": password
	})
	
	var headers = ["Content-Type: application/json"]
	var error = http_request.request(Globals.backend_ip + "/users", headers, HTTPClient.METHOD_POST, body)
	
	if error != OK:
		register_error_label.text = "Failed to connect to server"
		register_button.disabled = false
		register_button.text = "Register"
		http_request.queue_free()

##Handle register response
func _on_register_completed(result, response_code, headers, body):
	var http_request = get_node(^"HTTPRequest")
	http_request.queue_free()
	
	register_button.disabled = false
	register_button.text = "Register"
	
	if response_code == 201:
		#Registration successful -> login automatically
		register_error_label.modulate = Color.GREEN
		register_error_label.text = "Registration successful! Logging in..."
		
		
		await get_tree().create_timer(1.0).timeout
		username_input.text = register_username_input.text
		password_input.text = register_password_input.text
		_on_login_pressed()
	else:
		var error_message = "Registration failed"
		var json = JSON.parse_string(body.get_string_from_utf8())
		if json and json.has("error"):
			error_message = json["error"]
		register_error_label.modulate = Color.RED
		register_error_label.text = error_message
