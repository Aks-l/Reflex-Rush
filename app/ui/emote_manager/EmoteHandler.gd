extends Node

var emote_lookup: Dictionary[int, Emote] = {}

func recieve_emote(emote_id: int) -> Texture2D:
	var img = emote_lookup.get(emote_id, null)
	if img: return img.image
	return null
