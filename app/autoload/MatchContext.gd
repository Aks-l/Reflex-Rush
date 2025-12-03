# res://autoload/MatchContext.gd
extends Node

var ws: WebSocketPeer

#Legacy player data
var player_id:int = 1
var elo:int = 1200

#Current match data
var game_id:int = 0
var opponent_username:String = ""
var server_ip:String = ""
var server_port:int = 0
var seed = 0
var mode: String = ""

func set_data(pid:int, e:int) -> void:
	player_id = pid
	elo = e

func reset():
	game_id = 0
	opponent_username = ""
	server_ip = ""
	server_port = 0
	seed = 0
