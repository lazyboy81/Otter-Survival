package map_maker

import (
	"encoding/json"
	"testing"

	"otter-survival/collision"
)

func TestLoadMapDepthProps(t *testing.T) {
	t.Chdir("..")
	world := LoadMap()
	if world == nil {
		t.Fatal("failed to load Tideline Ruins")
	}
	if got := len(world.DepthProps); got != 34 {
		t.Fatalf("got %d depth props, want 34 trees and lamps", got)
	}
	if got := len(world.Collision.Solids); got != 58 {
		t.Fatalf("got %d collision objects, want 58", got)
	}

	var objects, foreground []Tile
	for _, layer := range *world.RenderTiles {
		if len(layer.Tiles) != world.Width*world.Height {
			t.Fatalf("layer %q changed its tile grid length", layer.Name)
		}
		switch layer.Name {
		case "Objects":
			objects = layer.Tiles
		case "Foreground":
			foreground = layer.Tiles
		}
	}
	if objects == nil || foreground == nil {
		t.Fatal("missing source layers for depth props")
	}

	for i, prop := range world.DepthProps {
		if i > 0 && prop.BaseY < world.DepthProps[i-1].BaseY {
			t.Fatal("depth props are out of draw order")
		}
		if len(prop.tiles) != 2 {
			t.Fatalf("depth prop %d contains %d tiles, want base and top", i, len(prop.tiles))
		}
		base, top := prop.tiles[0], prop.tiles[1]
		if prop.BaseY != base.y+world.TileHeight || base.x != top.x || base.y-top.y != world.TileHeight {
			t.Fatalf("depth prop %d does not group a vertical pair at its base", i)
		}
		baseIndex := (base.y/world.TileHeight)*world.Width + base.x/world.TileWidth
		topIndex := (top.y/world.TileHeight)*world.Width + top.x/world.TileWidth
		if !objects[baseIndex].empty || !foreground[topIndex].empty {
			t.Fatalf("depth prop %d would also be drawn in a static tile layer", i)
		}
	}
}

func TestTiledCollisionShapes(t *testing.T) {
	bounds := collision.Rect{Width: 100, Height: 100}
	var object Object
	if err := json.Unmarshal([]byte(`{"id":1,"x":10.5,"y":20.25,"width":12.5,"height":8.25}`), &object); err != nil {
		t.Fatal(err)
	}
	if got, err := solidFromObject(object, bounds); err != nil || got.X != 10.5 || got.Y != 20.25 || got.Width != 12.5 {
		t.Fatalf("Tiled subpixel coordinates must be preserved: %+v, %v", got, err)
	}
	for _, extra := range []string{
		`"rotation":45`, `"ellipse":true`, `"point":true`,
		`"polygon":[{"x":0,"y":0}]`, `"polyline":[{"x":0,"y":0}]`,
		`"gid":1`, `"text":{}`, `"template":"wall.tx"`,
		`"x":-1`, `"width":0`, `"height":200`,
	} {
		t.Run(extra, func(t *testing.T) {
			var invalid Object
			data := `{"x":10,"y":20,"width":12,"height":8,` + extra + `}`
			if err := json.Unmarshal([]byte(data), &invalid); err != nil {
				t.Fatal(err)
			}
			if _, err := solidFromObject(invalid, bounds); err == nil {
				t.Fatal("unsupported or out-of-bounds solids must be rejected")
			}
		})
	}
}

func TestFindSpawn(t *testing.T) {
	world := &WorldMap{
		TileWidth: 16, TileHeight: 16,
		Collision: collision.World{
			Bounds: collision.Rect{Width: 96, Height: 96},
			Solids: []collision.Rect{{X: 32, Y: 32, Width: 32, Height: 32}},
		},
	}
	hitbox := collision.Rect{X: 6, Y: 16, Width: 12, Height: 8}
	preferred := collision.Rect{X: 32, Y: 32, Width: 24, Height: 24}
	spawn, ok := world.FindSpawn(preferred, hitbox)
	if !ok || !world.Collision.CanPlace(spawn, hitbox) || spawn == preferred {
		t.Fatal("blocked preferred placement must find a clear alternative")
	}
	if again, _ := world.FindSpawn(preferred, hitbox); again != spawn {
		t.Fatal("spawn fallback must be deterministic")
	}
	if unchanged, _ := world.FindSpawn(spawn, hitbox); unchanged != spawn {
		t.Fatal("a valid requested placement must be retained")
	}
	world.Collision.Solids = []collision.Rect{world.Collision.Bounds}
	if _, ok := world.FindSpawn(preferred, hitbox); ok {
		t.Fatal("a fully occupied map has no valid spawn")
	}
}
