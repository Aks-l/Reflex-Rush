extends HBoxContainer

func set_data(name: String, enemyname: String,score: Variant,enemyscore: Variant,result: String, enemyresult: String,date: String = "") -> void:
	$meVBoxContainer/name.text = name
	$meVBoxContainer/score.text = str(score)
	$meVBoxContainer/result.text = result.capitalize()

	$enemyVBoxContainer/enemyname.text = enemyname
	$enemyVBoxContainer/enemyscore.text = str(enemyscore)
	$enemyVBoxContainer/enemyresult.text = enemyresult.capitalize()

	$VBoxContainer/Date.text = date.split("T")[0] 
	
