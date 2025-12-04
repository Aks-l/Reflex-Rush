extends Node

# Volume adjustment constants (in dB) for fine-tuning
# Negative values reduce volume, positive increase
const MUSIC_DB_ADJUST := -12.0
const SFX_CLICK_DB_ADJUST := -6.0  # Button click
const SFX_THUNDER_DB_ADJUST := -6.0  # Thunder effect

@onready var music_player: AudioStreamPlayer = %MusicPlayer
@onready var sfx_player: AudioStreamPlayer = %SFXPlayer
@onready var sfx_player_2: AudioStreamPlayer = %SFXPlayer2  # For overlapping sounds

# Preload audio streams
var music_main_menu := preload("res://resources/audio/music/Mole-Dance.mp3")
var music_gameplay := preload("res://resources/audio/music/Pixel-Rush.mp3")
var sfx_button_click := preload("res://resources/audio/sfx/button-click.mp3")
var sfx_thunder := preload("res://resources/audio/sfx/thunder-sound-effect.mp3")

var current_music: AudioStream = null

func _ready() -> void:
	# Set bus assignments
	music_player.bus = "Music"
	sfx_player.bus = "SFX"
	sfx_player_2.bus = "SFX"

	# Apply volume adjustments
	music_player.volume_db = MUSIC_DB_ADJUST
	sfx_player.volume_db = 0.0  # Default, adjusted per-sound
	sfx_player_2.volume_db = 0.0

	# Allow music to continue playing when game is paused (for game over screen)
	music_player.process_mode = Node.PROCESS_MODE_ALWAYS

## Play main menu music
func play_menu_music() -> void:
	_play_music(music_main_menu, true)

## Play gameplay music (plays once, doesn't loop - continues through score screen)
func play_gameplay_music() -> void:
	_play_music(music_gameplay, false)

## Stop all music
func stop_music() -> void:
	music_player.stop()
	current_music = null

## Play mole click sound (red, orange, blue moles)
func play_mole_click() -> void:
	_play_sfx(sfx_button_click, SFX_CLICK_DB_ADJUST)

## Play thunder sound (blue moles special)
func play_thunder() -> void:
	_play_sfx(sfx_thunder, SFX_THUNDER_DB_ADJUST)

## Internal: Play music with optional looping
func _play_music(stream: AudioStream, loop: bool = true) -> void:
	if current_music == stream and music_player.playing:
		return  # Already playing this track

	# Duplicate stream to modify loop property without affecting the preloaded resource
	var stream_copy = stream.duplicate() if stream is AudioStreamMP3 else stream
	if stream_copy is AudioStreamMP3:
		stream_copy.loop = loop

	music_player.stream = stream_copy
	music_player.play()
	current_music = stream

## Internal: Play SFX with volume adjustment
func _play_sfx(stream: AudioStream, db_adjust: float = 0.0) -> void:
	# Use secondary player if primary is busy
	var player := sfx_player if not sfx_player.playing else sfx_player_2

	player.stream = stream
	player.volume_db = db_adjust
	player.play()
