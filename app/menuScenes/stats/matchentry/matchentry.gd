extends HBoxContainer

func set_data(display_name: String, enemyname: String, result: String, enemyresult: String,game_mode: String,date: String = "", ) -> void:
	$meVBoxContainer/name.text = display_name
	$meVBoxContainer/result.text = result.capitalize()

	$enemyVBoxContainer/enemyname.text = enemyname
	$enemyVBoxContainer/enemyresult.text = enemyresult.capitalize()

	$VBoxContainer/Date.text = date.split("T")[0] 
	$VBoxContainer/gamemode.text = game_mode
	
