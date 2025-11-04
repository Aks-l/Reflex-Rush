extends CanvasLayer

@onready var container: HBoxContainer = $EmoteContainer
@export var emotes: Array[Emote]

func _ready() -> void:
	populate()

func populate() -> void:
	for e in emotes:
		EmoteHandler.emote_lookup[e.id] = e
		
		var b := TextureButton.new()
		b.texture_normal = e.image
		b.pressed.connect(Callable(self, "send_emote").bind(e.id))
		container.add_child(b)

func toggle_visible():
	self.visible = !self.visible

func send_emote(id: int):
	WSHandlers.send_emote(MatchContext.ws, MatchContext.player_id, id)
	self.visible = false
