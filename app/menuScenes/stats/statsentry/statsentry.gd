extends SplitContainer

func set_data(key: String, value: Variant) -> void:
	$Key.text = key
	$Value.text = str(value)
