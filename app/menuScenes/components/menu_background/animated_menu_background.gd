extends ColorRect
class_name AnimatedMenuBackground

##Menu background with animated gradient

@export var pulse_speed: float = 0.5  ##Frequency of animation
@export var pulse_intensity: float = 0.5  ##Intensity of center glow as a fraction (0-1)

var _time: float = 0.0
var _base_gradient: Gradient
var _shader_material: ShaderMaterial

func _ready():
	# Create shader material for animated gradient
	_shader_material = ShaderMaterial.new()
	var shader = Shader.new()
	shader.code = """
shader_type canvas_item;

uniform float time;
uniform float intensity = 0.15;

void fragment() {
	vec2 uv = UV;

	//Gradient based on vertical position
	float gradient_pos = uv.y;
	
	//Gradient colors: Dark blue to lighter blues
	vec3 color1 = vec3(0.059, 0.125, 0.153);
	vec3 color2 = vec3(0.125, 0.227, 0.263);
	vec3 color3 = vec3(0.173, 0.325, 0.392);
	
	//Interpolation
	vec3 gradient_color;
	if (gradient_pos < 0.5) {
		gradient_color = mix(color1, color2, gradient_pos * 2.0);
	} else {
		gradient_color = mix(color2, color3, (gradient_pos - 0.5) * 2.0);
	}
	
	//Pulsing brighter in center
	vec2 center = vec2(0.5, 0.3);
	float dist = distance(uv, center);
	float pulse = sin(time * 2.0) * 0.5 + 0.5;
	float glow = (1.0 - smoothstep(0.0, 0.8, dist)) * intensity * pulse;
	
	//Horizontal lines
	float lines = sin(uv.y * 20.0 + time * 0.5) * 0.02;
	
	//Final color
	vec3 final_color = gradient_color + vec3(glow) + vec3(lines);

	//Darker edges
	vec2 edge_coords = uv * (1.0 - uv.yx);
	float edge_darkened = pow(edge_coords.x * edge_coords.y * 15.0, 0.3);
	final_color *= edge_darkened;

	COLOR = vec4(final_color, 1.0);
}
"""
	_shader_material.shader = shader
	material = _shader_material

func _process(delta: float) -> void:
	_time += delta * pulse_speed
	if _shader_material:
		_shader_material.set_shader_parameter("time", _time)
		_shader_material.set_shader_parameter("intensity", pulse_intensity)
