extends Node3D

@export var server_base_url := "http://localhost:8080"
@export var account_prefix := "godot-player"

const INPUT_SEND_INTERVAL := 0.05
const CAMERA_OFFSET := Vector3(0, 16, 18)
const FIRST_PERSON_EYE_HEIGHT := 1.65
const WORLD_MIN := -50.0
const WORLD_MAX := 50.0
const MOUSE_SENSITIVITY := 0.0025
const HARVESTABLE_TREE_SCALE := 3.5
const HARVESTABLE_ROCK_SCALE := 1.2
const SERVER_MAP_GROUND_Y := 0.0
const OBJECT_BASE_SCALES := {
	"tree_pine": 3.4,
	"tree_oak": 3.0,
	"tree_fat": 2.8,
	"rock_large": 1.15,
	"rock_small": 0.85,
	"mountain_high": 3.6,
	"grass": 0.95,
	"grass_large": 1.1,
	"bush": 1.05,
	"flower_yellow": 0.9,
	"flower_purple": 0.9,
	"log": 1.0,
	"campfire": 1.0,
	"tent": 1.05,
	"path_stone": 0.95,
	"bridge": 1.0,
}
const TREE_ASSET_PATHS := [
	"res://assets/vendor/kenney/nature-kit/Models/GLTF format/tree_pineTallA_detailed.glb",
	"res://assets/vendor/kenney/nature-kit/Models/GLTF format/tree_pineRoundA.glb",
	"res://assets/nature_pack/trees/PineTree_A.tscn",
]
const ROCK_ASSET_PATHS := [
	"res://assets/vendor/kenney/survival-kit/Models/GLB format/resource-stone-large.glb",
	"res://assets/vendor/kenney/nature-kit/Models/GLTF format/rock_tallJ.glb",
	"res://assets/nature_pack/rocks/RockCluster_A.tscn",
]
const TENT_ASSET_PATHS := ["res://assets/vendor/kenney/survival-kit/Models/GLB format/tent.glb"]
const WORKBENCH_ASSET_PATHS := ["res://assets/vendor/kenney/survival-kit/Models/GLB format/workbench.glb"]
const CHEST_ASSET_PATHS := ["res://assets/vendor/kenney/survival-kit/Models/GLB format/chest.glb"]
const BARREL_ASSET_PATHS := ["res://assets/vendor/kenney/survival-kit/Models/GLB format/barrel.glb"]
const NATURE_KIT_BASE := "res://assets/vendor/kenney/nature-kit/Models/GLTF format/"
const KENNEY_ASSET_CATALOG_PATH := "res://assets/vendor/kenney/asset_catalog.json"
const NATURE_ASSET_PATHS := {
	"ground_grass": "ground_grass.glb",
	"ground_path": "ground_pathStraight.glb",
	"ground_path_bend": "ground_pathBend.glb",
	"ground_path_end": "ground_pathEnd.glb",
	"ground_path_cross": "ground_pathCross.glb",
	"ground_path_split": "ground_pathSplit.glb",
	"ground_river": "ground_riverStraight.glb",
	"ground_river_bend": "ground_riverBend.glb",
	"ground_river_end": "ground_riverEnd.glb",
	"ground_river_cross": "ground_riverCross.glb",
	"ground_river_split": "ground_riverSplit.glb",
	"bridge": "bridge_woodNarrow.glb",
	"tree_oak": "tree_oak.glb",
	"tree_pine": "tree_pineTallA_detailed.glb",
	"tree_fat": "tree_fat.glb",
	"rock_large": "rock_largeA.glb",
	"rock_small": "rock_smallH.glb",
	"mountain_high": "cliff_large_rock.glb",
	"rock_tall": "rock_tallJ.glb",
	"grass": "grass.glb",
	"grass_large": "grass_large.glb",
	"flower_yellow": "flower_yellowA.glb",
	"flower_purple": "flower_purpleB.glb",
	"bush": "plant_bushDetailed.glb",
	"log": "log_large.glb",
	"campfire": "campfire_logs.glb",
	"tent": "tent_detailedOpen.glb",
	"path_stone": "path_stone.glb",
}
const NATURE_ASSET_ALIASES := {
	"ground_path": "ground_pathStraight",
	"ground_path_bend": "ground_pathBend",
	"ground_path_end": "ground_pathEnd",
	"ground_path_cross": "ground_pathCross",
	"ground_path_split": "ground_pathSplit",
	"ground_river": "ground_riverStraight",
	"ground_river_bend": "ground_riverBend",
	"ground_river_end": "ground_riverEnd",
	"ground_river_cross": "ground_riverCross",
	"ground_river_split": "ground_riverSplit",
	"bridge": "bridge_woodNarrow",
}
const TILE_ROTATIONS := {
	"ground_path": {
		"NS": 0.0,
		"EW": PI / 2.0,
	},
	"ground_river": {
		"NS": 0.0,
		"EW": PI / 2.0,
	},
	"ground_path_end": {
		"S": 0.0,
		"E": PI / 2.0,
		"N": PI,
		"W": -PI / 2.0,
	},
	"ground_river_end": {
		"S": 0.0,
		"E": PI / 2.0,
		"N": PI,
		"W": -PI / 2.0,
	},
	"ground_path_bend": {
		"ES": 0.0,
		"NE": PI / 2.0,
		"NW": PI,
		"SW": -PI / 2.0,
	},
	"ground_river_bend": {
		"ES": 0.0,
		"NE": PI / 2.0,
		"NW": PI,
		"SW": -PI / 2.0,
	},
	"ground_path_split": {
		"ESW": 0.0,
		"NES": PI / 2.0,
		"NEW": PI,
		"NSW": -PI / 2.0,
	},
	"ground_river_split": {
		"ESW": 0.0,
		"NES": PI / 2.0,
		"NEW": PI,
		"NSW": -PI / 2.0,
	},
	"ground_path_cross": {
		"NESW": 0.0,
	},
	"ground_river_cross": {
		"NESW": 0.0,
	},
	"bridge": {
		"EW": 0.0,
		"NS": PI / 2.0,
	},
}
const TILE_SURFACE_OVERRIDES := {
	"ground_river": {"grass": [1], "water": [2]},
	"ground_river_bend": {"grass": [2], "water": [3]},
	"ground_river_end": {"grass": [1], "water": [2]},
	"ground_river_split": {"grass": [2], "water": [3]},
	"ground_river_cross": {"grass": [0], "water": [3]},
	"ground_path": {"grass": [1]},
	"ground_path_bend": {"grass": [1]},
	"ground_path_end": {"grass": [1]},
	"ground_path_split": {"grass": [2]},
	"ground_path_cross": {"grass": [0]},
}

@onready var http: HTTPRequest = $HTTPRequest
@onready var status_label: Label = $HUD/Status
@onready var help_label: Label = $HUD/Help
@onready var camera: Camera3D = $Camera3D
@onready var terrain: MeshInstance3D = $World/Terrain
@onready var players_root: Node3D = $World/Players
@onready var resources_root: Node3D = $World/Resources
@onready var scenery_root: Node3D = $World/Scenery

var ws := WebSocketPeer.new()
var http_action := ""
var account_id := ""
var access_token := ""
var self_id := ""
var input_elapsed := 0.0
var last_input := Vector2.ZERO
var first_person := false
var view_yaw := 0.0
var view_pitch := -0.08

var player_nodes := {}
var resource_nodes := {}
var inventory := {}
var tree_asset: PackedScene
var rock_asset: PackedScene
var tent_asset: PackedScene
var workbench_asset: PackedScene
var chest_asset: PackedScene
var barrel_asset: PackedScene
var loaded_tree_asset_path := ""
var loaded_rock_asset_path := ""
var nature_assets := {}
var nature_asset_paths := {}
var semantic_asset_variants := {}
var server_map_loaded := false
var server_tile_size := 10.0
var server_tile_types := {}
var backpack_panel: PanelContainer
var backpack_items_box: VBoxContainer
var backpack_open := false
var equipped_tool := ""

var player_material: StandardMaterial3D
var self_material: StandardMaterial3D
var tree_material: StandardMaterial3D
var tree_dark_material: StandardMaterial3D
var trunk_material: StandardMaterial3D
var trunk_dark_material: StandardMaterial3D
var rock_material: StandardMaterial3D
var rock_dark_material: StandardMaterial3D
var terrain_material: Material
var grass_material: StandardMaterial3D
var meadow_material: StandardMaterial3D
var dirt_material: StandardMaterial3D
var sand_material: StandardMaterial3D
var flower_yellow_material: StandardMaterial3D
var flower_purple_material: StandardMaterial3D
var shrub_material: StandardMaterial3D
var water_material: StandardMaterial3D
var river_water_material: StandardMaterial3D
var camp_material: StandardMaterial3D


func _ready() -> void:
	_load_asset_pack()
	_create_materials()
	_setup_environment()
	_create_backpack_ui()
	_build_terrain()
	http.request_completed.connect(_on_http_request_completed)
	account_id = _load_or_create_account_id()
	_set_status("Logging in as %s..." % account_id)
	_login()


func _load_asset_pack() -> void:
	_load_nature_kit_assets()

	var tree_result := _load_first_scene_result(TREE_ASSET_PATHS)
	tree_asset = tree_result.scene
	loaded_tree_asset_path = tree_result.path

	var rock_result := _load_first_scene_result(ROCK_ASSET_PATHS)
	rock_asset = rock_result.scene
	loaded_rock_asset_path = rock_result.path

	tent_asset = _load_first_scene(TENT_ASSET_PATHS)
	workbench_asset = _load_first_scene(WORKBENCH_ASSET_PATHS)
	chest_asset = _load_first_scene(CHEST_ASSET_PATHS)
	barrel_asset = _load_first_scene(BARREL_ASSET_PATHS)

	print("Tree asset: ", loaded_tree_asset_path if loaded_tree_asset_path != "" else "procedural fallback")
	print("Rock asset: ", loaded_rock_asset_path if loaded_rock_asset_path != "" else "procedural fallback")


func _load_nature_kit_assets() -> void:
	nature_assets.clear()
	nature_asset_paths.clear()
	semantic_asset_variants.clear()

	for key in NATURE_ASSET_PATHS.keys():
		var path := NATURE_KIT_BASE + str(NATURE_ASSET_PATHS[key])
		nature_asset_paths[key] = path

	_load_kenney_asset_catalog()

	for alias in NATURE_ASSET_ALIASES.keys():
		var target_key := str(NATURE_ASSET_ALIASES[alias])
		if nature_asset_paths.has(target_key):
			nature_asset_paths[alias] = nature_asset_paths[target_key]


func _load_kenney_asset_catalog() -> void:
	if not FileAccess.file_exists(KENNEY_ASSET_CATALOG_PATH):
		push_warning("Kenney asset catalog missing: " + KENNEY_ASSET_CATALOG_PATH)
		return

	var catalog_text := FileAccess.get_file_as_string(KENNEY_ASSET_CATALOG_PATH)
	var parsed = JSON.parse_string(catalog_text)
	if typeof(parsed) != TYPE_DICTIONARY:
		push_warning("Kenney asset catalog is not valid JSON.")
		return

	var assets: Array = parsed.get("assets", [])
	for asset in assets:
		if typeof(asset) != TYPE_DICTIONARY:
			continue

		var asset_key := str(asset.get("key", ""))
		var asset_path := _catalog_path_to_res_path(str(asset.get("path", "")))
		if asset_key == "" or asset_path == "":
			continue

		nature_asset_paths[asset_key] = asset_path
		_register_catalog_semantic_variant(asset)


func _catalog_path_to_res_path(path: String) -> String:
	if path == "":
		return ""

	var project_prefix := "client-godot/"
	if path.begins_with(project_prefix):
		return "res://" + path.substr(project_prefix.length())

	if path.begins_with("res://"):
		return path

	return ""


func _register_catalog_semantic_variant(asset: Dictionary) -> void:
	var key := str(asset.get("key", ""))
	var role := str(asset.get("role", ""))

	match role:
		"tree":
			if key.contains("pine"):
				_add_semantic_variant("tree_pine", key)
			elif key.contains("oak"):
				_add_semantic_variant("tree_oak", key)
			elif key.contains("fat"):
				_add_semantic_variant("tree_fat", key)
		"bush":
			_add_semantic_variant("bush", key)
		"grass":
			if key.contains("large"):
				_add_semantic_variant("grass_large", key)
			else:
				_add_semantic_variant("grass", key)
		"flower":
			if key.contains("purple"):
				_add_semantic_variant("flower_purple", key)
			elif key.contains("yellow"):
				_add_semantic_variant("flower_yellow", key)
		"harvestable_rock":
			_add_semantic_variant("rock_large", key)
		"rock_detail":
			if key.contains("tall"):
				_add_semantic_variant("rock_tall", key)
			elif key.contains("small") or key.contains("flat"):
				_add_semantic_variant("rock_small", key)
		"wood_resource":
			_add_semantic_variant("log", key)
		"camp_prop":
			if key.contains("campfire"):
				_add_semantic_variant("campfire", key)
			elif key.contains("tent"):
				_add_semantic_variant("tent", key)
			elif key.contains("workbench"):
				_add_semantic_variant("workbench", key)
			elif key.contains("chest"):
				_add_semantic_variant("chest", key)
			elif key.contains("barrel"):
				_add_semantic_variant("barrel", key)
		"terrain_block":
			if key.contains("cliff_large") or key.contains("cliff_block") or key.contains("stone_large"):
				_add_semantic_variant("mountain_high", key)
		"path_detail":
			_add_semantic_variant("path_stone", key)


func _add_semantic_variant(semantic_key: String, asset_key: String) -> void:
	if not semantic_asset_variants.has(semantic_key):
		semantic_asset_variants[semantic_key] = []

	var variants: Array = semantic_asset_variants[semantic_key]
	if not variants.has(asset_key):
		variants.append(asset_key)


func _load_first_scene(paths: Array) -> PackedScene:
	return _load_first_scene_result(paths).scene


func _load_first_scene_result(paths: Array) -> Dictionary:
	for path in paths:
		var asset := load(str(path))
		if asset is PackedScene:
			return {
				"scene": asset,
				"path": str(path),
			}

	return {
		"scene": null,
		"path": "",
	}


func _process(delta: float) -> void:
	_poll_websocket()
	_send_input_tick(delta)
	_follow_self()


func _unhandled_input(event: InputEvent) -> void:
	if event is InputEventKey and event.pressed and not event.echo:
		if event.keycode == KEY_E:
			_send_ws({"type": "player.gather"})
		elif event.keycode == KEY_B:
			_toggle_backpack()
		elif event.keycode == KEY_V:
			_toggle_camera_mode()
		elif event.keycode == KEY_ESCAPE and first_person:
			_set_first_person(false)

	if first_person and event is InputEventMouseMotion:
		view_yaw -= event.relative.x * MOUSE_SENSITIVITY
		view_pitch = clamp(view_pitch - event.relative.y * MOUSE_SENSITIVITY, -1.15, 0.85)


func _create_materials() -> void:
	self_material = _material(Color(0.78, 0.18, 0.12), 0.72)
	player_material = _material(Color(0.12, 0.32, 0.72), 0.68)
	tree_material = _material(Color(0.16, 0.58, 0.18), 0.92)
	tree_dark_material = _material(Color(0.06, 0.34, 0.12), 0.95)
	trunk_material = _material(Color(0.42, 0.23, 0.1), 0.98)
	trunk_dark_material = _material(Color(0.22, 0.11, 0.045), 1.0)
	rock_material = _material(Color(0.46, 0.43, 0.38), 0.96)
	rock_dark_material = _material(Color(0.18, 0.17, 0.15), 1.0)
	terrain_material = _terrain_vertex_color_material()
	grass_material = _material(Color(0.18, 0.62, 0.22), 0.98)
	meadow_material = _material(Color(0.28, 0.68, 0.23), 0.96)
	dirt_material = _material(Color(0.48, 0.31, 0.16), 0.98)
	sand_material = _material(Color(0.72, 0.62, 0.36), 0.92)
	flower_yellow_material = _material(Color(1.0, 0.82, 0.12), 0.7)
	flower_purple_material = _material(Color(0.62, 0.32, 0.9), 0.7)
	shrub_material = _material(Color(0.09, 0.43, 0.16), 0.95)
	water_material = _material(Color(0.05, 0.38, 0.62, 0.76), 0.18)
	water_material.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	river_water_material = _material(Color(0.18, 0.62, 0.92), 0.2)
	camp_material = _material(Color(0.68, 0.42, 0.18), 0.85)


func _material(color: Color, roughness := 0.85) -> StandardMaterial3D:
	var mat := StandardMaterial3D.new()
	mat.albedo_color = color
	mat.roughness = roughness
	return mat


func _terrain_vertex_color_material() -> ShaderMaterial:
	var shader := Shader.new()
	shader.code = """
shader_type spatial;
render_mode diffuse_burley, specular_schlick_ggx;

varying vec3 world_pos;

float hash(vec2 p) {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453123);
}

void vertex() {
	world_pos = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xyz;
}

void fragment() {
	float fine = hash(floor(world_pos.xz * 2.4));
	float broad = hash(floor(world_pos.xz * 0.42));
	vec3 base = COLOR.rgb;
	base *= 0.88 + fine * 0.18;
	base = mix(base, base * vec3(0.82, 0.9, 0.72), broad * 0.18);
	ALBEDO = base;
	ROUGHNESS = 0.96;
}
"""

	var mat := ShaderMaterial.new()
	mat.shader = shader
	return mat


func _create_backpack_ui() -> void:
	backpack_panel = PanelContainer.new()
	backpack_panel.visible = false
	backpack_panel.mouse_filter = Control.MOUSE_FILTER_STOP
	backpack_panel.set_anchors_preset(Control.PRESET_TOP_RIGHT)
	backpack_panel.offset_left = -330.0
	backpack_panel.offset_top = 72.0
	backpack_panel.offset_right = -20.0
	backpack_panel.offset_bottom = 430.0
	$HUD.add_child(backpack_panel)

	var margin := MarginContainer.new()
	margin.add_theme_constant_override("margin_left", 14)
	margin.add_theme_constant_override("margin_top", 12)
	margin.add_theme_constant_override("margin_right", 14)
	margin.add_theme_constant_override("margin_bottom", 12)
	backpack_panel.add_child(margin)

	backpack_items_box = VBoxContainer.new()
	backpack_items_box.add_theme_constant_override("separation", 8)
	margin.add_child(backpack_items_box)
	_refresh_backpack_ui()


func _toggle_backpack() -> void:
	backpack_open = not backpack_open
	backpack_panel.visible = backpack_open
	_refresh_backpack_ui()


func _refresh_backpack_ui() -> void:
	if backpack_items_box == null:
		return

	for child in backpack_items_box.get_children():
		child.queue_free()

	var title := Label.new()
	title.text = "背包 / 工具"
	title.add_theme_font_size_override("font_size", 18)
	backpack_items_box.add_child(title)

	var tool_hint := Label.new()
	tool_hint.text = "目前工具: %s" % (_display_item_name(equipped_tool) if equipped_tool != "" else "未裝備")
	backpack_items_box.add_child(tool_hint)

	_add_tool_button("axe", "斧頭", "砍樹較快")
	_add_tool_button("pickaxe", "稿子", "採石必備")

	var separator := HSeparator.new()
	backpack_items_box.add_child(separator)

	for item_id in ["wood", "stone", "axe", "pickaxe"]:
		var row := Label.new()
		row.text = "%s x%d" % [_display_item_name(item_id), int(inventory.get(item_id, 0))]
		backpack_items_box.add_child(row)

	var hint := Label.new()
	hint.text = "B 開關背包，E 採集資源"
	backpack_items_box.add_child(hint)


func _add_tool_button(item_id: String, label_text: String, description: String) -> void:
	var button := Button.new()
	var owned := int(inventory.get(item_id, 0)) > 0
	button.text = "%s%s - %s" % [label_text, " (已裝備)" if equipped_tool == item_id else "", description]
	button.disabled = not owned
	button.pressed.connect(func(): _equip_tool(item_id))
	backpack_items_box.add_child(button)


func _equip_tool(item_id: String) -> void:
	equipped_tool = item_id
	_send_ws({
		"type": "player.equip",
		"data": {
			"slot": "tool",
			"itemId": item_id,
		},
	})
	_refresh_backpack_ui()


func _display_item_name(item_id: String) -> String:
	match item_id:
		"wood":
			return "木材"
		"stone":
			return "石頭"
		"axe":
			return "斧頭"
		"pickaxe":
			return "稿子"
		_:
			return item_id


func _setup_environment() -> void:
	var world_environment := WorldEnvironment.new()
	var environment := Environment.new()
	var sky := Sky.new()
	var sky_material := ProceduralSkyMaterial.new()
	sky_material.sky_top_color = Color(0.22, 0.48, 0.82)
	sky_material.sky_horizon_color = Color(0.86, 0.91, 0.95)
	sky_material.ground_bottom_color = Color(0.08, 0.24, 0.12)
	sky_material.ground_horizon_color = Color(0.34, 0.52, 0.26)
	sky.sky_material = sky_material
	environment.background_mode = Environment.BG_SKY
	environment.sky = sky
	environment.ambient_light_color = Color(0.78, 0.78, 0.68)
	environment.ambient_light_energy = 0.72
	environment.fog_enabled = false
	environment.fog_density = 0.0
	environment.fog_light_color = Color(0.78, 0.88, 0.85)
	world_environment.environment = environment
	add_child(world_environment)

	var sun := get_node_or_null("Sun") as DirectionalLight3D
	if sun != null:
		sun.rotation_degrees = Vector3(-48.0, -35.0, 0.0)
		sun.light_energy = 2.2
		sun.light_angular_distance = 0.75
		sun.shadow_opacity = 0.62


func _build_terrain() -> void:
	var mesh := ArrayMesh.new()
	var vertices := PackedVector3Array()
	var normals := PackedVector3Array()
	var colors := PackedColorArray()
	var indices := PackedInt32Array()
	var size := 96
	var step := (WORLD_MAX - WORLD_MIN) / float(size)

	for z in range(size + 1):
		for x in range(size + 1):
			var world_x := WORLD_MIN + x * step
			var world_z := WORLD_MIN + z * step
			vertices.append(Vector3(world_x, _terrain_height(world_x, world_z), world_z))
			normals.append(_terrain_normal(world_x, world_z))
			colors.append(_terrain_color(world_x, world_z))

	for z in range(size):
		for x in range(size):
			var i := z * (size + 1) + x
			indices.append(i)
			indices.append(i + size + 1)
			indices.append(i + 1)
			indices.append(i + 1)
			indices.append(i + size + 1)
			indices.append(i + size + 2)

	var arrays := []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = vertices
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_COLOR] = colors
	arrays[Mesh.ARRAY_INDEX] = indices
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	terrain.mesh = mesh
	terrain.material_override = terrain_material


func _terrain_height(x: float, z: float) -> float:
	var ridge := sin(x * 0.18) * 0.9
	var rolling := cos(z * 0.14) * 0.7
	var detail := sin((x + z) * 0.08) * 0.35
	return ridge + rolling + detail


func _visual_ground_height(x: float, z: float) -> float:
	if server_map_loaded:
		return SERVER_MAP_GROUND_Y
	return _terrain_height(x, z)


func _track_server_tile_type(grid_key: String, tile_type: String) -> void:
	if tile_type.begins_with("ground_river"):
		server_tile_types[grid_key] = tile_type
		return

	if tile_type == "ground_grass":
		if not server_tile_types.has(grid_key):
			server_tile_types[grid_key] = tile_type
		return

	if not server_tile_types.has(grid_key):
		server_tile_types[grid_key] = tile_type


func _is_blocked_resource_position(x: float, z: float) -> bool:
	if not server_map_loaded or server_tile_size <= 0.0:
		return false

	var gx := int(round(x / server_tile_size))
	var gz := int(round(z / server_tile_size))
	var tile_type := str(server_tile_types.get("%d:%d" % [gx, gz], "ground_grass"))
	return tile_type != "ground_grass"


func _terrain_color(x: float, z: float) -> Color:
	var h: float = _terrain_height(x, z)
	var noise: float = sin(x * 0.34 + z * 0.18) * 0.5 + cos(z * 0.29) * 0.5
	var water_dist: float = Vector2(x, z).distance_to(Vector2(-24, 28))
	var path_dist: float = abs(z + 5.0 + sin(x * 0.12) * 4.0)

	if water_dist < 14.5:
		return Color(0.82, 0.69, 0.36).lerp(Color(0.34, 0.68, 0.23), clamp((water_dist - 7.0) / 7.5, 0.0, 1.0))
	if path_dist < 2.2 and x > -36 and x < 28:
		return Color(0.58, 0.36, 0.16)
	if h > 1.25:
		return Color(0.31, 0.58, 0.2).lerp(Color(0.48, 0.43, 0.28), clamp((h - 1.25) / 1.4, 0.0, 1.0))
	if noise > 0.35:
		return Color(0.28, 0.74, 0.22)
	if noise < -0.45:
		return Color(0.1, 0.5, 0.18)

	return Color(0.26, 0.63, 0.2)


func _terrain_normal(x: float, z: float) -> Vector3:
	var sample := 0.35
	var left := _terrain_height(x - sample, z)
	var right := _terrain_height(x + sample, z)
	var back := _terrain_height(x, z - sample)
	var front := _terrain_height(x, z + sample)
	return Vector3(left - right, sample * 2.0, back - front).normalized()


func _build_scenery() -> void:
	push_warning("No server map received; scenery generation skipped.")


func _render_server_map(map_data) -> void:
	if typeof(map_data) != TYPE_DICTIONARY:
		server_map_loaded = false
		server_tile_types.clear()
		terrain.visible = true
		_build_scenery()
		return

	terrain.visible = false
	server_map_loaded = true
	server_tile_size = float(map_data.get("tileSize", 10.0))
	server_tile_types.clear()

	for child in scenery_root.get_children():
		child.queue_free()

	var tiles: Array = map_data.get("tiles", [])
	var objects: Array = map_data.get("objects", [])

	if tiles.is_empty():
		terrain.visible = true
		_build_scenery()
		return

	var grass_bases := {}

	for tile in tiles:
		if typeof(tile) != TYPE_DICTIONARY:
			continue

		var tile_type := str(tile.get("type", ""))
		var grid_key := "%d:%d" % [int(tile.get("gridX", 0)), int(tile.get("gridZ", 0))]
		_track_server_tile_type(grid_key, tile_type)
		if tile_type.begins_with("ground_path"):
			if not grass_bases.has(grid_key):
				grass_bases[grid_key] = tile

	for grid_key in grass_bases.keys():
		_render_map_entry(grass_bases[grid_key], true, "ground_grass", -0.001)

	for tile in tiles:
		_render_map_entry(tile, true)

	for object in objects:
		_render_map_entry(object, false)

	call_deferred("_finalize_world_grounding")


func _render_map_entry(entry, is_tile: bool, forced_key: String = "", height_offset_override = null) -> void:
	if typeof(entry) != TYPE_DICTIONARY:
		return

	var key := forced_key if forced_key != "" else str(entry.get("type", ""))
	if key == "":
		return

	var x := float(entry.get("x", 0.0))
	var z := float(entry.get("z", 0.0))
	var y := 0.0 if is_tile else _visual_ground_height(x, z)
	var scale := float(entry.get("scale", 1.0))
	if not is_tile:
		scale = _object_visual_scale(key, scale)
	var connections := str(entry.get("connections", ""))
	var rotation := 0.0
	if is_tile:
		if forced_key == "":
			rotation = _tile_rotation(key, connections, float(entry.get("rotation", 0.0)))
	else:
		rotation = float(entry.get("rotation", 0.0))
	var height_offset := SERVER_MAP_GROUND_Y if is_tile else 0.0
	if height_offset_override != null:
		height_offset = float(height_offset_override)

	var instance := _add_nature_asset(
		key,
		Vector3(x, y + height_offset, z),
		scale,
		rotation,
		str(entry.get("id", ""))
	)

	if instance == null:
		return

	if key == "bridge":
		instance.position.y += 0.025
	elif not is_tile:
		_snap_visual_to_ground(instance, _visual_ground_height(x, z))

	if key.begins_with("ground_"):
		_disable_shadows_recursive(instance)

	if key == "ground_grass":
		_apply_material_override_recursive(instance, grass_material)
	elif key.begins_with("ground_river") or key.begins_with("ground_path"):
		_apply_tile_surface_materials(instance, key)


func _object_visual_scale(key: String, server_scale: float) -> float:
	var base_scale := float(OBJECT_BASE_SCALES.get(key, 1.0))
	return base_scale * server_scale


func _tile_rotation(key: String, connections: String, fallback: float) -> float:
	if not TILE_ROTATIONS.has(key):
		return fallback

	var table: Dictionary = TILE_ROTATIONS[key]
	var normalized := _normalize_connections(connections)
	if table.has(normalized):
		return float(table[normalized])

	return fallback


func _normalize_connections(connections: String) -> String:
	var result := ""
	for direction in ["N", "E", "S", "W"]:
		if connections.contains(direction):
			result += direction
	return result


func _generate_nature_kit_map() -> void:
	_create_nature_ground_tiles()
	_create_nature_river()
	_create_nature_path()
	_create_nature_forests()
	_create_nature_detail_props()


func _create_nature_ground_tiles() -> void:
	var tile_size := 10.0
	for gx in range(-5, 6):
		for gz in range(-5, 6):
			var pos := Vector3(gx * tile_size, -0.02, gz * tile_size)
			var tile := _add_nature_asset("ground_grass", pos, 1.0, 0.0)
			if tile != null:
				tile.scale = Vector3.ONE * 2.0


func _create_nature_river() -> void:
	for i in range(-4, 5):
		var x := -24.0 + sin(float(i) * 0.75) * 4.0
		var z := float(i) * 8.0
		var river_key := "ground_river_bend" if i in [-2, 2] else "ground_river"
		var river := _add_nature_asset(river_key, Vector3(x, 0.01, z), 1.45, PI / 2.0 + sin(float(i)) * 0.18)
		if river != null:
			river.scale = Vector3.ONE * 1.55

	var bridge := _add_nature_asset("bridge", Vector3(-23.0, 0.18, -3.5), 1.35, PI / 2.0)
	if bridge != null:
		bridge.scale = Vector3.ONE * 1.45


func _create_nature_path() -> void:
	for i in range(11):
		var t: float = float(i) / 10.0
		var x: float = lerp(-38.0, 35.0, t)
		var z: float = -7.0 + sin(t * TAU * 0.85) * 4.0
		var path_key: String = "ground_path_bend" if i in [2, 7] else "ground_path"
		_add_nature_asset(path_key, Vector3(x, 0.08, z), 1.15, PI / 2.0 + sin(t * PI) * 0.2)

	for i in range(14):
		var t: float = float(i) / 13.0
		var x: float = lerp(-34.0, 28.0, t)
		var z: float = -5.0 + sin(x * 0.12) * 4.0
		_add_nature_asset("path_stone", Vector3(x, _terrain_height(x, z) + 0.06, z), randf_range(0.85, 1.2), randf_range(-PI, PI))


func _create_nature_forests() -> void:
	var forest_positions := [
		Vector2(-43, -37), Vector2(-35, -30), Vector2(-25, -42), Vector2(-14, -36),
		Vector2(22, -42), Vector2(36, -34), Vector2(44, -22), Vector2(38, 34),
		Vector2(24, 43), Vector2(-34, 37), Vector2(-45, 20), Vector2(-41, 2),
		Vector2(8, 36), Vector2(16, 28), Vector2(-18, 28), Vector2(-28, 15),
	]
	var tree_keys: Array[String] = ["tree_pine", "tree_oak", "tree_fat"]

	for p in forest_positions:
		var key: String = tree_keys[randi_range(0, tree_keys.size() - 1)]
		var tree: Node3D = _add_nature_asset(key, Vector3(p.x, _terrain_height(p.x, p.y), p.y), randf_range(1.0, 1.55), randf_range(-PI, PI))
		if tree == null:
			tree = _create_environment_tree()
			tree.position = Vector3(p.x, _terrain_height(p.x, p.y), p.y)
			tree.rotation.y = randf_range(-PI, PI)
			tree.scale = Vector3.ONE * randf_range(0.9, 1.2)
			scenery_root.add_child(tree)


func _create_nature_detail_props() -> void:
	for i in range(90):
		var x := randf_range(WORLD_MIN + 5, WORLD_MAX - 5)
		var z := randf_range(WORLD_MIN + 5, WORLD_MAX - 5)
		if Vector2(x, z).distance_to(Vector2(-24, 0)) < 8:
			continue

		var key := "grass_large" if randf() > 0.55 else "grass"
		_add_nature_asset(key, Vector3(x, _terrain_height(x, z) + 0.02, z), randf_range(0.65, 1.35), randf_range(-PI, PI))

	for i in range(42):
		var x := randf_range(WORLD_MIN + 8, WORLD_MAX - 8)
		var z := randf_range(WORLD_MIN + 8, WORLD_MAX - 8)
		var key := "flower_yellow" if randf() > 0.5 else "flower_purple"
		_add_nature_asset(key, Vector3(x, _terrain_height(x, z) + 0.03, z), randf_range(0.85, 1.25), randf_range(-PI, PI))

	for i in range(28):
		var x := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		var z := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		var key := "bush" if randf() > 0.35 else "rock_large"
		_add_nature_asset(key, Vector3(x, _terrain_height(x, z), z), randf_range(0.7, 1.25), randf_range(-PI, PI))

	for i in range(10):
		var x := randf_range(WORLD_MIN + 10, WORLD_MAX - 10)
		var z := randf_range(WORLD_MIN + 10, WORLD_MAX - 10)
		_add_nature_asset("log", Vector3(x, _terrain_height(x, z) + 0.08, z), randf_range(0.7, 1.2), randf_range(-PI, PI))


func _add_nature_asset(key: String, position: Vector3, scale_factor: float, yaw: float, salt: String = "") -> Node3D:
	var asset_key := _resolve_nature_asset_key(key, salt)
	var asset := _get_nature_asset(asset_key)
	if asset == null:
		return null

	var instance := _instantiate_asset(asset)
	if instance == null:
		return null

	instance.position = position
	instance.scale = Vector3.ONE * scale_factor
	instance.rotation.y = yaw
	scenery_root.add_child(instance)
	return instance


func _finalize_world_grounding() -> void:
	for child in scenery_root.get_children():
		if child is Node3D:
			_snap_visual_to_ground(child, SERVER_MAP_GROUND_Y)

	for child in resources_root.get_children():
		if child is Node3D:
			_snap_visual_to_ground(child, SERVER_MAP_GROUND_Y)


func _snap_visual_to_ground(root: Node3D, ground_y: float) -> void:
	call_deferred("_align_visual_bottom_to_y", root, ground_y)


func _align_visual_bottom_to_y(root: Node3D, ground_y: float) -> void:
	if root == null or not is_instance_valid(root):
		return

	_force_update_world_transform(root)
	var bottom_y := _lowest_mesh_world_y(root)
	if bottom_y == INF:
		return

	root.global_position.y += ground_y - bottom_y


func _force_update_world_transform(node: Node) -> void:
	if node is Node3D:
		(node as Node3D).force_update_transform()

	for child in node.get_children():
		_force_update_world_transform(child)


func _lowest_mesh_world_y(node: Node) -> float:
	var lowest := INF
	var found := false

	if node is MeshInstance3D:
		var mesh_instance := node as MeshInstance3D
		if mesh_instance.mesh != null:
			var aabb := mesh_instance.global_transform * mesh_instance.get_aabb()
			lowest = minf(lowest, aabb.position.y)
			found = true

	for child in node.get_children():
		var child_lowest := _lowest_mesh_world_y(child)
		if child_lowest < INF:
			lowest = minf(lowest, child_lowest)
			found = true

	if not found:
		return INF

	return lowest


func _resolve_nature_asset_key(key: String, salt: String = "") -> String:
	if not semantic_asset_variants.has(key):
		return key

	var variants: Array = semantic_asset_variants[key]
	if variants.is_empty():
		return key

	var stable_salt := salt if salt != "" else key
	var index := _stable_variant_index(stable_salt, variants.size())
	return str(variants[index])


func _stable_variant_index(seed: String, count: int) -> int:
	if count <= 0:
		return 0

	var value := 0
	for i in range(seed.length()):
		value = (value * 31 + seed.unicode_at(i)) % 2147483647

	return value % count


func _get_nature_asset(asset_key: String) -> PackedScene:
	if nature_assets.has(asset_key):
		return nature_assets[asset_key]

	if not nature_asset_paths.has(asset_key):
		return null

	var path := str(nature_asset_paths[asset_key])
	var asset := load(path)
	if asset is PackedScene:
		nature_assets[asset_key] = asset
		return asset

	push_warning("Kenney asset not loaded: " + path)
	return null


func _apply_material_override_recursive(node: Node, material: Material) -> void:
	if node is MeshInstance3D:
		node.material_override = material

	for child in node.get_children():
		_apply_material_override_recursive(child, material)


func _disable_shadows_recursive(node: Node) -> void:
	if node is GeometryInstance3D:
		(node as GeometryInstance3D).cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF

	for child in node.get_children():
		_disable_shadows_recursive(child)


func _apply_tile_surface_materials(node: Node, tile_key: String) -> void:
	if node is MeshInstance3D:
		var mesh_inst := node as MeshInstance3D
		if mesh_inst.mesh != null:
			for surface_index in range(mesh_inst.mesh.get_surface_count()):
				var surface_material := mesh_inst.mesh.surface_get_material(surface_index)
				if surface_material == null:
					continue

				var override_kind := _tile_surface_override_kind(tile_key, surface_index, surface_material)
				if override_kind == "water":
					mesh_inst.set_surface_override_material(surface_index, river_water_material)
				elif override_kind == "grass":
					mesh_inst.set_surface_override_material(surface_index, grass_material)

	for child in node.get_children():
		_apply_tile_surface_materials(child, tile_key)


func _tile_surface_override_kind(tile_key: String, surface_index: int, surface_material: Material) -> String:
	var material_name := surface_material.resource_name.to_lower()
	if material_name.contains("water"):
		return "water"
	if material_name == "grass":
		return "grass"

	if not TILE_SURFACE_OVERRIDES.has(tile_key):
		return ""

	var overrides: Dictionary = TILE_SURFACE_OVERRIDES[tile_key]
	if overrides.has("water"):
		var water_surfaces: Array = overrides["water"]
		if water_surfaces.has(surface_index):
			return "water"

	if overrides.has("grass"):
		var grass_surfaces: Array = overrides["grass"]
		if grass_surfaces.has(surface_index):
			return "grass"

	return ""


func _create_dirt_path() -> void:
	var mesh := ArrayMesh.new()
	var vertices := PackedVector3Array()
	var normals := PackedVector3Array()
	var indices := PackedInt32Array()
	var path_points := 40
	var width := 3.2

	for i in range(path_points):
		var x: float = lerp(-34.0, 28.0, float(i) / float(path_points - 1))
		var z: float = -5.0 + sin(x * 0.12) * 4.0
		var next_x: float = lerp(-34.0, 28.0, clamp(float(i + 1) / float(path_points - 1), 0.0, 1.0))
		var next_z: float = -5.0 + sin(next_x * 0.12) * 4.0
		var tangent := Vector2(next_x - x, next_z - z).normalized()
		var normal := Vector2(-tangent.y, tangent.x)
		var left := Vector2(x, z) + normal * width * 0.5
		var right := Vector2(x, z) - normal * width * 0.5

		vertices.append(Vector3(left.x, _terrain_height(left.x, left.y) + 0.04, left.y))
		vertices.append(Vector3(right.x, _terrain_height(right.x, right.y) + 0.04, right.y))
		normals.append(Vector3.UP)
		normals.append(Vector3.UP)

	for i in range(path_points - 1):
		var base := i * 2
		indices.append(base)
		indices.append(base + 2)
		indices.append(base + 1)
		indices.append(base + 1)
		indices.append(base + 2)
		indices.append(base + 3)

	var arrays := []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = vertices
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_INDEX] = indices
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)

	var path := MeshInstance3D.new()
	path.mesh = mesh
	path.material_override = dirt_material
	scenery_root.add_child(path)


func _create_water() -> void:
	var water := MeshInstance3D.new()
	var mesh := PlaneMesh.new()
	mesh.size = Vector2(34, 18)
	water.mesh = mesh
	water.material_override = water_material
	water.position = Vector3(-24, -0.18, 28)
	water.rotation.y = 0.18
	scenery_root.add_child(water)


func _create_shoreline() -> void:
	for i in range(30):
		var angle := TAU * i / 30.0
		var rx := cos(angle) * randf_range(14.5, 17.5)
		var rz := sin(angle) * randf_range(7.5, 10.2)
		var x := -24 + rx
		var z := 28 + rz
		var pebble := _create_rock_cluster(randf_range(0.25, 0.45))
		pebble.position = Vector3(x, _terrain_height(x, z) + 0.02, z)
		scenery_root.add_child(pebble)


func _create_camp_site() -> void:
	var fire_ring := Node3D.new()
	fire_ring.name = "CampSite"
	fire_ring.position = Vector3(4, _terrain_height(4, -6), -6)
	scenery_root.add_child(fire_ring)

	for i in range(8):
		var angle := TAU * i / 8.0
		var stone := _create_rock_cluster(0.32)
		stone.position = Vector3(cos(angle) * 1.15, 0.12, sin(angle) * 1.15)
		fire_ring.add_child(stone)

	for i in range(3):
		var log := MeshInstance3D.new()
		var log_mesh := CylinderMesh.new()
		log_mesh.top_radius = 0.12
		log_mesh.bottom_radius = 0.14
		log_mesh.height = 1.8
		log.mesh = log_mesh
		log.material_override = trunk_material
		log.position = Vector3(0, 0.18, 0)
		log.rotation = Vector3(0, TAU * i / 3.0, PI / 2.0)
		fire_ring.add_child(log)

	var flame := MeshInstance3D.new()
	var flame_mesh := CylinderMesh.new()
	flame_mesh.bottom_radius = 0.32
	flame_mesh.top_radius = 0.04
	flame_mesh.height = 1.05
	flame.mesh = flame_mesh
	flame.position.y = 0.6
	var flame_material := _material(Color(1.0, 0.38, 0.05), 0.35)
	flame_material.emission_enabled = true
	flame_material.emission = Color(1.0, 0.28, 0.02)
	flame_material.emission_energy_multiplier = 1.6
	flame.material_override = flame_material
	fire_ring.add_child(flame)

	var fire_light := OmniLight3D.new()
	fire_light.position.y = 1.3
	fire_light.light_color = Color(1.0, 0.42, 0.12)
	fire_light.light_energy = 1.8
	fire_light.omni_range = 7.0
	fire_ring.add_child(fire_light)


func _create_vendor_survival_props() -> void:
	_add_asset_instance(tent_asset, Vector3(7.2, _terrain_height(7.2, -9.5), -9.5), 1.25, -0.45)
	_add_asset_instance(workbench_asset, Vector3(1.2, _terrain_height(1.2, -9.4), -9.4), 1.0, 0.25)
	_add_asset_instance(chest_asset, Vector3(2.9, _terrain_height(2.9, -7.9), -7.9), 0.95, 0.7)
	_add_asset_instance(barrel_asset, Vector3(5.7, _terrain_height(5.7, -7.2), -7.2), 0.9, -0.15)


func _add_asset_instance(asset: PackedScene, position: Vector3, scale_factor: float, yaw: float) -> Node3D:
	var instance := _instantiate_asset(asset)
	if instance == null:
		return null

	instance.position = position
	instance.scale = Vector3.ONE * scale_factor
	instance.rotation.y = yaw
	scenery_root.add_child(instance)
	return instance


func _create_background_forest() -> void:
	var positions := [
		Vector2(-42, -36), Vector2(-35, -28), Vector2(-28, -43), Vector2(-18, -35),
		Vector2(24, -42), Vector2(36, -35), Vector2(43, -24), Vector2(35, 34),
		Vector2(22, 42), Vector2(-34, 36), Vector2(-44, 18), Vector2(-39, 4),
	]

	for p in positions:
		var tree := _create_environment_tree()
		tree.position = Vector3(p.x, _terrain_height(p.x, p.y), p.y)
		tree.rotation.y = randf_range(-PI, PI)
		tree.scale = Vector3.ONE * randf_range(0.85, 1.25)
		scenery_root.add_child(tree)


func _create_environment_tree() -> Node3D:
	var tree := _instantiate_asset(tree_asset)
	if tree == null:
		return _create_realistic_tree()

	return tree


func _create_grass_patches() -> void:
	for i in range(180):
		var x := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		var z := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		if Vector2(x, z).distance_to(Vector2(-24, 28)) < 14:
			continue

		var patch := MeshInstance3D.new()
		var blade := BoxMesh.new()
		blade.size = Vector3(randf_range(0.06, 0.11), randf_range(0.35, 0.75), randf_range(0.04, 0.08))
		patch.mesh = blade
		patch.material_override = grass_material
		patch.position = Vector3(x, _terrain_height(x, z) + blade.size.y * 0.5, z)
		patch.rotation.y = randf_range(-PI, PI)
		scenery_root.add_child(patch)


func _create_flower_patches() -> void:
	for i in range(44):
		var x := randf_range(-38, 38)
		var z := randf_range(-38, 34)
		if Vector2(x, z).distance_to(Vector2(-24, 28)) < 13:
			continue

		var flower := Node3D.new()
		flower.position = Vector3(x, _terrain_height(x, z), z)
		scenery_root.add_child(flower)

		for j in range(randi_range(3, 6)):
			var stem := MeshInstance3D.new()
			var stem_mesh := CylinderMesh.new()
			stem_mesh.top_radius = 0.015
			stem_mesh.bottom_radius = 0.02
			stem_mesh.height = randf_range(0.28, 0.48)
			stem.mesh = stem_mesh
			stem.material_override = grass_material
			stem.position = Vector3(randf_range(-0.28, 0.28), stem_mesh.height * 0.5, randf_range(-0.28, 0.28))
			flower.add_child(stem)

			var bloom := MeshInstance3D.new()
			var bloom_mesh := SphereMesh.new()
			bloom_mesh.radius = randf_range(0.055, 0.085)
			bloom_mesh.height = bloom_mesh.radius * 1.4
			bloom.mesh = bloom_mesh
			bloom.material_override = flower_yellow_material if randf() > 0.45 else flower_purple_material
			bloom.position = stem.position + Vector3(0, stem_mesh.height * 0.55, 0)
			flower.add_child(bloom)


func _create_shrub_patches() -> void:
	for i in range(28):
		var x := randf_range(WORLD_MIN + 8, WORLD_MAX - 8)
		var z := randf_range(WORLD_MIN + 8, WORLD_MAX - 8)
		if Vector2(x, z).distance_to(Vector2(-24, 28)) < 12:
			continue

		var shrub := MeshInstance3D.new()
		var mesh := SphereMesh.new()
		mesh.radius = randf_range(0.45, 0.85)
		mesh.height = randf_range(0.55, 1.0)
		shrub.mesh = mesh
		shrub.material_override = shrub_material
		shrub.position = Vector3(x, _terrain_height(x, z) + mesh.height * 0.35, z)
		shrub.scale = Vector3(randf_range(1.0, 1.6), randf_range(0.55, 0.85), randf_range(0.9, 1.4))
		shrub.rotation.y = randf_range(-PI, PI)
		scenery_root.add_child(shrub)


func _create_fallen_logs() -> void:
	for i in range(9):
		var x := randf_range(WORLD_MIN + 10, WORLD_MAX - 10)
		var z := randf_range(WORLD_MIN + 10, WORLD_MAX - 10)
		if Vector2(x, z).distance_to(Vector2(-24, 28)) < 14:
			continue

		var log := Node3D.new()
		log.position = Vector3(x, _terrain_height(x, z) + 0.16, z)
		log.rotation = Vector3(randf_range(-0.08, 0.08), randf_range(-PI, PI), PI / 2.0 + randf_range(-0.08, 0.08))
		scenery_root.add_child(log)

		var trunk := MeshInstance3D.new()
		var mesh := CylinderMesh.new()
		mesh.top_radius = randf_range(0.16, 0.24)
		mesh.bottom_radius = mesh.top_radius * randf_range(1.0, 1.18)
		mesh.height = randf_range(2.0, 3.6)
		mesh.radial_segments = 9
		trunk.mesh = mesh
		trunk.material_override = trunk_material
		log.add_child(trunk)

		for j in range(3):
			var stripe := MeshInstance3D.new()
			var stripe_mesh := CylinderMesh.new()
			stripe_mesh.top_radius = mesh.top_radius * 1.015
			stripe_mesh.bottom_radius = mesh.bottom_radius * 1.015
			stripe_mesh.height = 0.035
			stripe_mesh.radial_segments = 9
			stripe.mesh = stripe_mesh
			stripe.material_override = trunk_dark_material
			stripe.position.y = lerp(-mesh.height * 0.38, mesh.height * 0.38, j / 2.0)
			log.add_child(stripe)


func _create_scattered_stones() -> void:
	for i in range(36):
		var x := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		var z := randf_range(WORLD_MIN + 6, WORLD_MAX - 6)
		if Vector2(x, z).distance_to(Vector2(-24, 28)) < 10:
			continue

		var stone := _create_environment_rock(randf_range(0.18, 0.34))
		stone.position = Vector3(x, _terrain_height(x, z) + 0.015, z)
		stone.rotation.y = randf_range(-PI, PI)
		scenery_root.add_child(stone)


func _create_environment_rock(scale_factor: float) -> Node3D:
	var rock := _instantiate_asset(rock_asset)
	if rock == null:
		return _create_rock_cluster(scale_factor)

	rock.scale = Vector3.ONE * scale_factor
	return rock


func _load_or_create_account_id() -> String:
	var cfg := ConfigFile.new()
	var err := cfg.load("user://openworld_godot.cfg")
	if err == OK:
		var saved := str(cfg.get_value("auth", "account_id", ""))
		if saved != "":
			return saved

	var generated := "%s-%d" % [account_prefix, randi_range(10000, 99999)]
	cfg.set_value("auth", "account_id", generated)
	cfg.save("user://openworld_godot.cfg")
	return generated


func _login() -> void:
	http_action = "login"
	var body := JSON.stringify({
		"platform": "local",
		"platformUserId": account_id,
	})
	var err := http.request(
		"%s/api/v1/auth/login" % server_base_url,
		["Content-Type: application/json"],
		HTTPClient.METHOD_POST,
		body
	)
	if err != OK:
		_set_status("Login request failed: %s" % err)


func _create_player() -> void:
	http_action = "create_player"
	var body := JSON.stringify({
		"name": account_id,
	})
	var err := http.request(
		"%s/api/v1/players" % server_base_url,
		[
			"Content-Type: application/json",
			"Authorization: Bearer %s" % access_token,
		],
		HTTPClient.METHOD_POST,
		body
	)
	if err != OK:
		_set_status("Create player request failed: %s" % err)


func _on_http_request_completed(_result: int, response_code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	var text := body.get_string_from_utf8()
	var data = JSON.parse_string(text)
	if response_code < 200 or response_code >= 300 or typeof(data) != TYPE_DICTIONARY:
		_set_status("HTTP %s failed: %s" % [http_action, text])
		return

	if http_action == "login":
		access_token = str(data.get("accessToken", ""))
		if access_token == "":
			_set_status("Login response did not include accessToken")
			return

		if bool(data.get("hasPlayer", false)):
			_connect_websocket()
		else:
			_set_status("Creating player...")
			_create_player()
		return

	if http_action == "create_player":
		access_token = str(data.get("accessToken", access_token))
		_connect_websocket()


func _connect_websocket() -> void:
	var ws_url := server_base_url
	ws_url = ws_url.replace("https://", "wss://")
	ws_url = ws_url.replace("http://", "ws://")
	ws_url = "%s/ws?token=%s" % [ws_url, access_token.uri_encode()]

	ws = WebSocketPeer.new()
	var err := ws.connect_to_url(ws_url)
	if err != OK:
		_set_status("WebSocket connect failed: %s" % err)
		return

	_set_status("Connecting WebSocket...")


func _poll_websocket() -> void:
	if ws.get_ready_state() == WebSocketPeer.STATE_CLOSED:
		return

	ws.poll()
	var state := ws.get_ready_state()
	if state == WebSocketPeer.STATE_OPEN:
		while ws.get_available_packet_count() > 0:
			var raw := ws.get_packet().get_string_from_utf8()
			var msg = JSON.parse_string(raw)
			if typeof(msg) == TYPE_DICTIONARY:
				_handle_ws_message(msg)
	elif state == WebSocketPeer.STATE_CLOSING:
		_set_status("WebSocket closing...")


func _handle_ws_message(msg: Dictionary) -> void:
	var msg_type := str(msg.get("type", ""))
	var data = msg.get("data", {})

	match msg_type:
		"world.init":
			self_id = str(data.get("self", {}).get("playerId", ""))
			_render_server_map(data.get("map", {}))
			_upsert_player(data.get("self", {}))
			for player in data.get("players", []):
				_upsert_player(player)
			_replace_resources(data.get("resources", []))
			_set_status("Connected: %s | players=%d resources=%d" % [self_id, player_nodes.size(), resource_nodes.size()])
		"player.moved":
			_upsert_player(data)
		"player.joined":
			_upsert_player(data.get("player", {}))
		"player.left":
			_remove_player(str(data.get("playerId", "")))
		"resource.snapshot":
			_replace_resources(data.get("resources", []))
		"resource.spawned":
			_upsert_resource(data.get("resource", {}))
		"resource.removed":
			_remove_resource(str(data.get("id", "")))
		"inventory.snapshot", "inventory.updated":
			inventory = data
			_refresh_backpack_ui()
			_set_status("Inventory updated: %s" % JSON.stringify(inventory))
		"player.equipped":
			if str(data.get("playerId", "")) == self_id and str(data.get("slot", "")) == "tool":
				equipped_tool = str(data.get("itemId", ""))
				_refresh_backpack_ui()
		"gather.started":
			_set_status("Gathering %s..." % str(data.get("resourceType", "resource")))
		"error":
			_set_status("Server error: %s" % str(data.get("message", "")))


func _send_input_tick(delta: float) -> void:
	input_elapsed += delta
	if input_elapsed < INPUT_SEND_INTERVAL:
		return
	input_elapsed = 0.0

	var input := _movement_input()
	if input == last_input and ws.get_ready_state() != WebSocketPeer.STATE_OPEN:
		return

	last_input = input
	_send_ws({
		"type": "player.input",
		"data": {
			"dx": input.x,
			"dz": input.y,
		},
	})


func _movement_input() -> Vector2:
	var dx := 0.0
	var dz := 0.0

	if Input.is_key_pressed(KEY_W):
		dz -= 1.0
	if Input.is_key_pressed(KEY_S):
		dz += 1.0
	if Input.is_key_pressed(KEY_A):
		dx -= 1.0
	if Input.is_key_pressed(KEY_D):
		dx += 1.0

	var input := Vector2(dx, dz)
	if input.length() > 1.0:
		input = input.normalized()

	if first_person and input != Vector2.ZERO:
		var forward := Vector2(-sin(view_yaw), -cos(view_yaw))
		var right := Vector2(cos(view_yaw), -sin(view_yaw))
		input = right * input.x + forward * -input.y
		if input.length() > 1.0:
			input = input.normalized()
	return input


func _send_ws(payload: Dictionary) -> void:
	if ws.get_ready_state() != WebSocketPeer.STATE_OPEN:
		return

	var text := JSON.stringify(payload)
	ws.put_packet(text.to_utf8_buffer())


func _upsert_player(data) -> void:
	if typeof(data) != TYPE_DICTIONARY:
		return

	var player_id := str(data.get("playerId", ""))
	if player_id == "":
		return

	var node: Node3D
	if player_nodes.has(player_id):
		node = player_nodes[player_id]
	else:
		node = _create_player_node(player_id == self_id)
		node.name = "Player_%s" % player_id.left(8)
		players_root.add_child(node)
		player_nodes[player_id] = node

	var x := float(data.get("x", 0.0))
	var z := float(data.get("z", 0.0))
	var y := float(data.get("y", _visual_ground_height(x, z)))
	node.position = Vector3(x, y, z)


func _create_player_node(is_self: bool) -> Node3D:
	var root := Node3D.new()

	var body := MeshInstance3D.new()
	var capsule := CapsuleMesh.new()
	capsule.radius = 0.35
	capsule.height = 1.8
	body.mesh = capsule
	body.position.y = 0.9
	body.material_override = self_material if is_self else player_material
	root.add_child(body)

	var head := MeshInstance3D.new()
	var head_mesh := SphereMesh.new()
	head_mesh.radius = 0.28
	head_mesh.height = 0.48
	head.mesh = head_mesh
	head.position.y = 1.95
	head.material_override = _material(Color(0.72, 0.52, 0.36), 0.75)
	root.add_child(head)

	var pack := MeshInstance3D.new()
	var pack_mesh := BoxMesh.new()
	pack_mesh.size = Vector3(0.42, 0.62, 0.18)
	pack.mesh = pack_mesh
	pack.position = Vector3(0, 1.18, 0.36)
	pack.material_override = camp_material
	root.add_child(pack)

	return root


func _remove_player(player_id: String) -> void:
	if not player_nodes.has(player_id):
		return

	player_nodes[player_id].queue_free()
	player_nodes.erase(player_id)


func _replace_resources(resources: Array) -> void:
	for id in resource_nodes.keys():
		resource_nodes[id].queue_free()
	resource_nodes.clear()

	for resource in resources:
		_upsert_resource(resource)

	call_deferred("_finalize_world_grounding")


func _upsert_resource(data) -> void:
	if typeof(data) != TYPE_DICTIONARY:
		return

	var resource_id := str(data.get("id", ""))
	if resource_id == "":
		return

	var node: Node3D
	if resource_nodes.has(resource_id):
		node = resource_nodes[resource_id]
	else:
		node = _create_resource_node(str(data.get("type", "")))
		node.name = "Resource_%s" % resource_id.left(8)
		resources_root.add_child(node)
		resource_nodes[resource_id] = node

	var x := float(data.get("x", 0.0))
	var z := float(data.get("z", 0.0))
	if _is_blocked_resource_position(x, z):
		node.visible = false
		return

	node.visible = true
	node.position = Vector3(x, _visual_ground_height(x, z), z)
	_snap_visual_to_ground(node, _visual_ground_height(x, z))


func _create_resource_node(resource_type: String) -> Node3D:
	if resource_type == "tree":
		var tree := _instantiate_asset(tree_asset)
		if tree == null:
			tree = _create_realistic_tree()
		tree.scale = Vector3.ONE * HARVESTABLE_TREE_SCALE
		return tree

	var rock := _instantiate_asset(rock_asset)
	if rock == null:
		return _create_rock_cluster(HARVESTABLE_ROCK_SCALE)

	rock.scale = Vector3.ONE * HARVESTABLE_ROCK_SCALE
	return rock


func _instantiate_asset(asset: PackedScene) -> Node3D:
	if asset == null:
		return null

	var instance := asset.instantiate()
	if instance is Node3D:
		return instance

	instance.queue_free()
	return null


func _create_realistic_tree() -> Node3D:
	var root := Node3D.new()
	root.rotation.y = randf_range(-PI, PI)

	var trunk := MeshInstance3D.new()
	var trunk_mesh := CylinderMesh.new()
	trunk_mesh.top_radius = randf_range(0.18, 0.24)
	trunk_mesh.bottom_radius = randf_range(0.36, 0.46)
	trunk_mesh.height = randf_range(3.1, 3.7)
	trunk_mesh.radial_segments = 12
	trunk.mesh = trunk_mesh
	trunk.position.y = trunk_mesh.height * 0.5
	trunk.material_override = trunk_material
	root.add_child(trunk)

	for i in range(5):
		var branch := MeshInstance3D.new()
		var branch_mesh := CylinderMesh.new()
		branch_mesh.top_radius = randf_range(0.035, 0.07)
		branch_mesh.bottom_radius = randf_range(0.09, 0.14)
		branch_mesh.height = randf_range(1.2, 1.85)
		branch_mesh.radial_segments = 8
		branch.mesh = branch_mesh
		branch.material_override = trunk_material
		branch.position = Vector3(0, 1.9 + i * 0.28, 0)
		branch.rotation = Vector3(randf_range(0.75, 1.0), TAU * i / 4.0 + randf_range(-0.25, 0.25), randf_range(0.25, 0.5))
		root.add_child(branch)

	for i in range(6):
		var root_piece := MeshInstance3D.new()
		var root_mesh := CylinderMesh.new()
		root_mesh.top_radius = 0.035
		root_mesh.bottom_radius = 0.075
		root_mesh.height = randf_range(0.7, 1.25)
		root_mesh.radial_segments = 7
		root_piece.mesh = root_mesh
		root_piece.material_override = trunk_dark_material
		root_piece.position = Vector3(0, 0.1, 0)
		root_piece.rotation = Vector3(PI / 2.0 + randf_range(-0.12, 0.12), TAU * i / 6.0, randf_range(-0.12, 0.12))
		root.add_child(root_piece)

	var foliage_layers := [
		{"y": 2.75, "radius": 1.65, "height": 1.65, "mat": tree_dark_material},
		{"y": 3.55, "radius": 1.4, "height": 1.5, "mat": tree_material},
		{"y": 4.28, "radius": 1.05, "height": 1.25, "mat": tree_material},
	]

	for layer in foliage_layers:
		var leaves := MeshInstance3D.new()
		var cone := CylinderMesh.new()
		cone.bottom_radius = float(layer["radius"])
		cone.top_radius = 0.08
		cone.height = float(layer["height"])
		cone.radial_segments = 12
		leaves.mesh = cone
		leaves.position = Vector3(randf_range(-0.12, 0.12), float(layer["y"]) + randf_range(-0.08, 0.08), randf_range(-0.12, 0.12))
		leaves.rotation.y = randf_range(-PI, PI)
		leaves.material_override = layer["mat"]
		root.add_child(leaves)

	return root


func _create_rock_cluster(scale_factor: float) -> Node3D:
	var root := Node3D.new()
	var rock_count := 3 + randi_range(0, 2)

	for i in range(rock_count):
		var rock := MeshInstance3D.new()
		var rock_mesh := SphereMesh.new()
		rock_mesh.radius = randf_range(0.32, 0.62) * scale_factor
		rock_mesh.height = randf_range(0.45, 0.9) * scale_factor
		rock.mesh = rock_mesh
		rock.position = Vector3(randf_range(-0.35, 0.35), rock_mesh.height * 0.35, randf_range(-0.28, 0.28))
		rock.rotation = Vector3(randf_range(-0.18, 0.18), randf_range(-PI, PI), randf_range(-0.18, 0.18))
		rock.scale = Vector3(randf_range(1.0, 1.55), randf_range(0.65, 0.95), randf_range(0.85, 1.25))
		rock.material_override = rock_material
		root.add_child(rock)

		var dark_face := MeshInstance3D.new()
		var face_mesh := BoxMesh.new()
		face_mesh.size = Vector3(rock_mesh.radius * randf_range(0.45, 0.85), 0.025, rock_mesh.radius * randf_range(0.2, 0.45))
		dark_face.mesh = face_mesh
		dark_face.material_override = rock_dark_material
		dark_face.position = rock.position + Vector3(0, rock_mesh.height * randf_range(0.18, 0.34), 0)
		dark_face.rotation = Vector3(randf_range(-0.35, 0.35), randf_range(-PI, PI), randf_range(-0.2, 0.2))
		root.add_child(dark_face)

	return root


func _remove_resource(resource_id: String) -> void:
	if not resource_nodes.has(resource_id):
		return

	resource_nodes[resource_id].queue_free()
	resource_nodes.erase(resource_id)


func _toggle_camera_mode() -> void:
	_set_first_person(not first_person)


func _set_first_person(enabled: bool) -> void:
	first_person = enabled
	Input.mouse_mode = Input.MOUSE_MODE_CAPTURED if first_person else Input.MOUSE_MODE_VISIBLE

	if self_id != "" and player_nodes.has(self_id):
		_set_player_model_visible(player_nodes[self_id], not first_person)

	_update_help_text()


func _set_player_model_visible(player: Node3D, visible: bool) -> void:
	for child in player.get_children():
		if child is MeshInstance3D:
			child.visible = visible


func _update_help_text() -> void:
	if first_person:
		help_label.text = "First person | Mouse look | W/A/S/D move | E gather | B backpack | V third person | Esc release mouse"
	else:
		help_label.text = "Third person | W/A/S/D move | E gather | B backpack | V first person"


func _follow_self() -> void:
	if self_id == "" or not player_nodes.has(self_id):
		return

	var target: Node3D = player_nodes[self_id]
	if first_person:
		var eye := target.position + Vector3(0, FIRST_PERSON_EYE_HEIGHT, 0)
		camera.position = eye
		camera.rotation = Vector3(view_pitch, view_yaw, 0)
	else:
		var offset := CAMERA_OFFSET.rotated(Vector3.UP, view_yaw * 0.25)
		camera.position = target.position + offset
		camera.look_at(target.position + Vector3(0, 0.9, 0), Vector3.UP)


func _set_status(text: String) -> void:
	status_label.text = text
	print(text)
