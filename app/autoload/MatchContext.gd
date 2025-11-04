# res://autoload/MatchContext.gd
extends Node

var ws: WebSocketPeer

var player_id:int = 1
var elo:int = 1200

var game_id:int = 0
var opponent_id:int = 0
var server_ip:String = ""
var server_port:int = 0
var seed = 0
var mode: String = ""

func set_data(pid:int, e:int) -> void:
	player_id = pid
	elo = e

func reset():
	game_id = 0
	opponent_id = 0
	server_ip = ""
	server_port = 0
	seed = 0
