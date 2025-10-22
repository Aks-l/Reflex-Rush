extends Node
class_name VersusHandler

# Config (ruleset-agnostic)
@export var spawn_interval: float = 1.2
@export var spawn_jitter: float = 0.0  

# External references (set in initialize)
var _grid: GridManager
var _spawner: MoleSpawner
var _possible_moles: Array[MoleType] = []
var _mole_size: float = 64.0

# User callbacks (provided by game)
var _on_press_user: Callable
var _on_miss_user: Callable

# State
var _rng := RandomNumberGenerator.new()
var _total_time: float = 0.0
var _positions: Array[Vector2] = []
var _busy_until := {}                # Vector2 -> float
var _events: Array[VersusEvent] = []
var _head: int = 0
var _active := false

# ---- public API -------------------------------------------------------------

func initialize(seed: int, total_time: float, grid: GridManager, spawner: MoleSpawner, mole_size: float, possible_moles: Array[MoleType], on_press: Callable, on_miss: Callable) -> void:
	_rng.seed = seed
	_total_time = total_time

	_grid = grid
	_spawner = spawner
	_mole_size = mole_size
	_possible_moles = possible_moles
	_on_press_user = on_press
	_on_miss_user = on_miss

	_prepare_grid_state()
	_build_timeline()
	_head = 0
	_active = true

func is_active() -> bool:
	return _active

func reset() -> void:
	_events.clear()
	_head = 0
	_active = false

# Call each frame with elapsed seconds (anchored to game timer)
func play_until(elapsed: float) -> void:
	if not _active:
		return

	# Retro-miss any fully expired, unseen events
	while _head < _events.size():
		var ev := _events[_head]
		if ev.resolved:
			_head += 1
			continue
		if ev.t_despawn <= elapsed and not ev.spawned:
			_mark_miss(_head, ev.mole_type)
			_head += 1
			continue
		break

	# Spawn any events currently in window
	var i := _head
	while i < _events.size():
		var ev2 := _events[i]
		if ev2.resolved or ev2.spawned:
			i += 1
			continue
		if ev2.t_spawn <= elapsed and elapsed < ev2.t_despawn:
			var remaining := ev2.t_despawn - elapsed
			if remaining < 0.01:
				remaining = 0.01
			_spawn_event_index(i, remaining)
			i += 1
			continue
		break

# ---- timeline build (no ruleset, no growth, no bursts) ---------------------

func _build_timeline() -> void:
	_events.clear()

	var t := 0.0
	while t < _total_time:
		var delay := _next_delay()
		t += delay
		if t >= _total_time:
			break

		var mt := _pick_mole_type()
		var life := _mole_life(mt)
		var pos := _pick_slot(t)

		_busy_until[pos] = t + life

		var ev := VersusEvent.new()
		ev.t_spawn = t
		ev.t_despawn = t + life
		ev.pos = pos
		ev.mole_type = mt
		_events.append(ev)

	_events.sort_custom(Callable(self, "_compare_events"))

# ---- helpers ---------------------------------------------------------------

func _prepare_grid_state() -> void:
	_positions = _grid.get_spawn_locations()
	_busy_until = {}
	for p in _positions:
		_busy_until[p] = 0.0

func _next_delay() -> float:
	var delay := spawn_interval
	if spawn_jitter > 0.0:
		var j := _rng.randf_range(-spawn_jitter, spawn_jitter)
		delay += j
	if delay < 0.05:
		delay = 0.05
	return delay

func _pick_slot(at_time: float) -> Vector2:
	var candidates: Array[Vector2] = []
	for p in _positions:
		var free_at := float(_busy_until.get(p, 0.0))
		if free_at <= at_time:
			candidates.append(p)
	if candidates.is_empty():
		var idx_any := int(_rng.randi() % _positions.size())
		return _positions[idx_any]
	var cidx := int(_rng.randi() % candidates.size())
	return candidates[cidx]

func _pick_mole_type() -> MoleType:
	var idx := int(_rng.randi() % _possible_moles.size())
	return _possible_moles[idx]

func _mole_life(mt: MoleType) -> float:
	var life := mt.lifetime
	if life <= 0.0:
		life = spawn_interval
	if life < 0.5:
		life = 0.5
	return life

func _compare_events(a: VersusEvent, b: VersusEvent) -> bool:
	return a.t_spawn < b.t_spawn

# ---- spawning + callbacks ---------------------------------------------------

func _spawn_event_index(idx: int, remaining_life: float) -> void:
	var ev := _events[idx]
	if ev.spawned or ev.resolved:
		return

	ev.spawned = true
	# wire callbacks with bound index so we can mark resolved before notifying game
	var pressed_cb := Callable(self, "_on_mole_pressed").bind(idx)
	var missed_cb := Callable(self, "_on_mole_missed").bind(idx, ev.mole_type)

	var mole := _spawner.spawn_mole_at(
		ev.pos,
		_mole_size,
		ev.mole_type,
		pressed_cb,
		missed_cb
	)

func _on_mole_pressed(points: float, idx: int) -> void:
	if idx >= 0 and idx < _events.size():
		var ev := _events[idx]
		ev.resolved = true
		if _on_press_user.is_valid():
			_on_press_user.call(points, ev.pos)
	_advance_head()


func _on_mole_missed(idx: int, mt: MoleType) -> void:
	if idx >= 0 and idx < _events.size():
		_events[idx].resolved = true
	if _on_miss_user.is_valid():
		_on_miss_user.call(mt)
	_advance_head()

func _mark_miss(idx: int, mt: MoleType) -> void:
	if idx >= 0 and idx < _events.size():
		_events[idx].resolved = true
	if _on_miss_user.is_valid():
		_on_miss_user.call(mt)

func _advance_head() -> void:
	while _head < _events.size() and _events[_head].resolved:
		_head += 1

# Public: resolve an opponent click at a grid position.
# elapsed = round elapsed seconds (use your game timer to compute)
func recieve_opponent_click(posx: int, posy:int, elapsed: float) -> void:
	var pos = Vector2(posx, posy)
	if not _active:
		return

	_free_mole_at(pos)

	_advance_head()


## Remove local mole at the recieved position
func _free_mole_at(pos: Vector2) -> void:
	var nodes := get_tree().get_nodes_in_group("spawned_moles")
	for m in nodes:
		if not is_instance_valid(m):
			continue
		if m.position == pos:
			m.queue_free()
			return
