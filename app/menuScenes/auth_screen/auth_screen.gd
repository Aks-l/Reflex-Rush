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
@onready var http_node = $restapi

#State, is login or register
var _is_login: bool = false

##Ready function, connect signals
func _ready():
	login_error_label.text = ""
	register_error_label.text = ""
	register_error_label.modulate = Color.RED
	
	#Connect button signals
	login_button.pressed.connect(_on_login_pressed)
	register_button.pressed.connect(_on_register_pressed)
	
	http_node.request_done.connect(_on_request_done)
	http_node.request_error.connect(_on_request_error)
	
	if close_button:
		close_button.pressed.connect(_on_close_pressed)

##Handle close button press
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
	_is_login = true
	
	var body = {
		"username": username,
		"password": password
	}
	
	http_node.unauth_request(Globals.backend_ip + "/auth/login", body, HTTPClient.METHOD_POST)

##Handle successful request
func _on_request_done(data, has_error: bool = false):
	print("Auth screen _on_request_done called: has_error= %s, data= %s" % [has_error, data])
	
	if has_error:
		print("Auth screen: has_error is true, returning early")
		return
	
	if _is_login:
		#Handle login response
		login_button.disabled = false
		login_button.text = "Login"
		_is_login = false
		
		if data:
			#Clear previous auth data
			print("Before clearing - old token (first 20): %s, old user: %s" % [Globals.session_token.substr(0, 20) if not Globals.session_token.is_empty() else "EMPTY", Globals.username])
			Globals.clear_auth()
			
			#Store session token and user info
			var new_token = data.get("sessionToken", "")
			var new_username = data.get("username", "")
			
			Globals.session_token = new_token
			Globals.refresh_token = data.get("refreshToken", "")
			Globals.username = new_username
			Globals.is_admin = data.get("isAdmin", false)
			Globals.session_expires_at = data.get("sessionExpiresAt", 0)
			Globals.refresh_expires_at = data.get("refreshExpiresAt", 0)
			Globals.save_auth()
			
			print("Login successful! User: %s" % Globals.username)
			print("  Updated Token stored (first 30 chars): %s" % new_token.substr(0, 30))
			print("  Globals.session_token (first 30): %s" % Globals.session_token.substr(0, 30))
			print("  Expires at: %s" % Globals.session_expires_at)
			print("  Match: %s" % (new_token == Globals.session_token))
			
			#Close auth screen
			queue_free()
		else:
			login_error_label.text = "Invalid response from server"
	else:
		#Handle registration response
		register_button.disabled = false
		register_button.text = "Register"
		
		#Automatic login if successful
		register_error_label.modulate = Color.GREEN
		register_error_label.text = "Registration successful! Logging in..."
		
		await get_tree().create_timer(1.0).timeout
		username_input.text = register_username_input.text
		password_input.text = register_password_input.text
		_on_login_pressed()

##Handle request error
func _on_request_error(error_message: String, _status_code: int):
	if _is_login:
		login_button.disabled = false
		login_button.text = "Login"
		_is_login = false
		login_error_label.text = error_message if not error_message.is_empty() else "Login failed"
	else:
		register_button.disabled = false
		register_button.text = "Register"
		register_error_label.modulate = Color.RED
		register_error_label.text = error_message if not error_message.is_empty() else "Registration failed"

##Handle register button press
func _on_register_pressed():
	register_error_label.text = ""
	register_error_label.modulate = Color.RED
	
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
	_is_login = false
	
	var body = {
		"username": username,
		"email": email,
		"display_name": display_name,
		"country_code": country_code,
		"password": password
	}
	
	http_node.unauth_request(Globals.backend_ip + "/users", body, HTTPClient.METHOD_POST)
