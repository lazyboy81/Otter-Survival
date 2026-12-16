package map_maker

import "testing"

func TestLoadMapDepthProps(t *testing.T) {
	t.Chdir("..")
	world := LoadMap()
	if world == nil {
		t.Fatal("failed to load Tideline Ruins")
	}
	if got := len(world.DepthProps); got != 34 {
		t.Fatalf("got %d depth props, want 34 trees and lamps", got)
	}
	if got := len(*world.Objects); got != 58 {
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
