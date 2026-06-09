#!/usr/bin/env python3
"""Build a semantic catalog for bundled Kenney GLB assets.

The game server should generate semantic world content (river bend, oak tree,
camp prop), while the Godot client resolves those semantics to concrete GLB
models. This script keeps the asset inventory reproducible as packs change.
"""

from __future__ import annotations

import json
from dataclasses import asdict, dataclass
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
KENNEY_ROOT = ROOT / "client-godot" / "assets" / "vendor" / "kenney"
OUTPUT = KENNEY_ROOT / "asset_catalog.json"

PACKS = {
    "nature-kit": KENNEY_ROOT / "nature-kit" / "Models" / "GLTF format",
    "survival-kit": KENNEY_ROOT / "survival-kit" / "Models" / "GLB format",
}

TILE_DEFAULT_SOCKETS = {
    "Straight": "NS",
    "Bend": "ES",
    "End": "S",
    "Split": "ESW",
    "Cross": "NESW",
}


@dataclass(frozen=True)
class AssetEntry:
    key: str
    pack: str
    path: str
    category: str
    role: str
    generation: str
    sockets: str = ""
    notes: str = ""


def terrain_socket(name: str, prefix: str) -> str:
    variant = name.removeprefix(prefix)
    for suffix, sockets in TILE_DEFAULT_SOCKETS.items():
        if variant == suffix:
            return sockets
    return ""


def classify(pack: str, file_path: Path) -> AssetEntry:
    stem = file_path.stem
    rel_path = file_path.relative_to(ROOT).as_posix()
    key = make_key(pack, stem)

    if stem == "ground_grass":
        return entry(key, pack, rel_path, "terrain", "base_ground", "fill_empty_tile")

    if stem.startswith("ground_river"):
        sockets = terrain_socket(stem, "ground_river")
        role = "river_tile" if sockets else "river_variant"
        generation = "socket_tile" if sockets else "optional_river_detail"
        notes = "Default sockets are measured from Kenney geometry." if sockets else "Needs visual review before socket use."
        return entry(key, pack, rel_path, "terrain", role, generation, sockets, notes)

    if stem.startswith("ground_path"):
        sockets = terrain_socket(stem, "ground_path")
        role = "path_tile" if sockets else "path_variant"
        generation = "socket_tile" if sockets else "optional_path_detail"
        notes = "Default sockets are measured from Kenney geometry." if sockets else "Needs visual review before socket use."
        return entry(key, pack, rel_path, "terrain", role, generation, sockets, notes)

    if stem.startswith("bridge"):
        role = "bridge_tile"
        generation = "place_on_river_crossing"
        notes = "Rotate by crossing direction; prefer narrow/round variants for small rivers."
        return entry(key, pack, rel_path, "terrain", role, generation, "NS", notes)

    if stem.startswith("path_"):
        return entry(key, pack, rel_path, "detail", "path_detail", "scatter_along_path")

    if stem.startswith(("tree", "plant_bush")):
        role = "tree" if stem.startswith("tree") else "bush"
        return entry(key, pack, rel_path, "vegetation", role, "scatter_by_biome")

    if stem.startswith(("grass", "flower", "cactus")):
        role = "grass" if stem.startswith("grass") else "flower" if stem.startswith("flower") else "cactus"
        return entry(key, pack, rel_path, "vegetation", role, "scatter_ground_detail")

    if stem.startswith(("rock", "stone", "resource-stone")):
        role = "harvestable_rock" if "resource-stone" in stem or stem.startswith("rock_large") else "rock_detail"
        generation = "spawn_resource_node" if role == "harvestable_rock" else "scatter_ground_detail"
        return entry(key, pack, rel_path, "resource", role, generation)

    if stem.startswith(("log", "resource-wood", "resource-planks")):
        return entry(key, pack, rel_path, "resource", "wood_resource", "spawn_resource_node_or_camp_detail")

    if stem.startswith(("campfire", "tent")) or stem in {"workbench", "chest", "barrel"}:
        return entry(key, pack, rel_path, "camp", "camp_prop", "place_in_camp_cluster")

    if stem.startswith(("cliff", "hill", "water", "ground")):
        return entry(key, pack, rel_path, "terrain", "terrain_block", "reserved_for_heightmap_or_biome")

    if stem.startswith(("wall", "floor", "roof", "fence", "door", "window", "ladder", "stairs")):
        return entry(key, pack, rel_path, "structure", "building_piece", "reserved_for_building_system")

    if stem.startswith(("bed", "bedroll", "box", "bucket", "bottle", "fish", "spear", "tool", "torch")):
        return entry(key, pack, rel_path, "prop", "survival_prop", "place_in_camp_or_inventory_scene")

    return entry(key, pack, rel_path, "misc", "unused", "manual_review")


def make_key(pack: str, stem: str) -> str:
    normalized = stem.replace("-", "_")
    if pack == "survival-kit":
        return f"survival_{normalized}"
    return normalized


def entry(
    key: str,
    pack: str,
    path: str,
    category: str,
    role: str,
    generation: str,
    sockets: str = "",
    notes: str = "",
) -> AssetEntry:
    return AssetEntry(
        key=key,
        pack=pack,
        path=path,
        category=category,
        role=role,
        generation=generation,
        sockets=sockets,
        notes=notes,
    )


def main() -> None:
    assets: list[AssetEntry] = []
    for pack, directory in PACKS.items():
        for file_path in sorted(directory.glob("*.glb")):
            assets.append(classify(pack, file_path))

    by_category: dict[str, int] = {}
    by_role: dict[str, int] = {}
    by_generation: dict[str, int] = {}
    for asset in assets:
        by_category[asset.category] = by_category.get(asset.category, 0) + 1
        by_role[asset.role] = by_role.get(asset.role, 0) + 1
        by_generation[asset.generation] = by_generation.get(asset.generation, 0) + 1

    payload = {
        "schema": 1,
        "source": "Kenney Nature Kit + Survival Kit GLB assets",
        "generated_by": "tools/catalog_kenney_assets.py",
        "summary": {
            "total": len(assets),
            "byCategory": dict(sorted(by_category.items())),
            "byRole": dict(sorted(by_role.items())),
            "byGeneration": dict(sorted(by_generation.items())),
        },
        "assets": [asdict(asset) for asset in assets],
    }

    OUTPUT.write_text(json.dumps(payload, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"wrote {OUTPUT.relative_to(ROOT)} ({len(assets)} assets)")


if __name__ == "__main__":
    main()
