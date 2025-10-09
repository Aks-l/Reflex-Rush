shader_type canvas_item;
render_mode unshaded;

uniform sampler2D screen_texture : hint_screen_texture, filter_linear_mipmap;
uniform int mode = 0; // 0 none, 1 protanopia, 2 deuteranopia, 3 tritanopia

vec3 apply_rows(vec3 c, vec3 r, vec3 g, vec3 b){
	return vec3(dot(c, r), dot(c, g), dot(c, b));
}

void fragment(){
	vec4 src = texture(screen_texture, SCREEN_UV);
	vec3 c = src.rgb;

	if (mode == 1){
		// Protanopia
		c = apply_rows(c, vec3(0.567, 0.433, 0.000),
		                  vec3(0.558, 0.442, 0.000),
		                  vec3(0.000, 0.242, 0.758));
	}else if (mode == 2){
		// Deuteranopia
		c = apply_rows(c, vec3(0.625, 0.375, 0.000),
		                  vec3(0.700, 0.300, 0.000),
		                  vec3(0.000, 0.300, 0.700));
	}else if (mode == 3){
		// Tritanopia
		c = apply_rows(c, vec3(0.950, 0.050, 0.000),
		                  vec3(0.000, 0.433, 0.567),
		                  vec3(0.000, 0.475, 0.525));
	}

	COLOR = vec4(c, src.a);
}
