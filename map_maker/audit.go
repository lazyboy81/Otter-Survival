package map_maker

import (
	"encoding/json"
	"fmt"
	"os"
	"otter-survival/collision"
)

// AuditSource compares runtime geometry with the authored file, including order
// and coordinates, so a correct count cannot hide moved or dropped colliders.
func (m WorldMap) AuditSource(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var source tileMap
	if err := json.Unmarshal(data, &source); err != nil {
		return err
	}
	if m.Width != source.Width || m.Height != source.Height || m.TileWidth != source.TileWidth || m.TileHeight != source.TileHeight ||
		m.Collision.Bounds != (collision.Rect{Width: float32(m.MapWidth()), Height: float32(m.MapHeight())}) {
		return fmt.Errorf("runtime map dimensions differ from authored dimensions")
	}
	solids, props := 0, 0
	for _, rawLayer := range source.Layers {
		layer, ok := rawLayer.(*ObjectGroup)
		if !ok {
			continue
		}
		switch layer.Name {
		case "Collision":
			for _, object := range layer.Objects {
				if solids >= len(m.Collision.Solids) || m.Collision.Solids[solids] != object.rect() {
					return fmt.Errorf("runtime solid %d differs from authored object %d", solids, object.Id)
				}
				solids++
			}
		case "DepthProps":
			props += len(layer.Objects)
		default:
			if len(layer.Objects) > 0 {
				return fmt.Errorf("unexpected environmental object layer %q; this slice supports only static Collision and DepthProps", layer.Name)
			}
		}
	}
	if solids != len(m.Collision.Solids) || props != len(m.DepthProps) {
		return fmt.Errorf("runtime collider or decoration count differs from source")
	}
	return nil
}

// ValidateAtlas checks every source rectangle that the renderer can draw, including
// the tiles moved out of static layers into depth-sorted props. No GPU is required.
func (m WorldMap) ValidateAtlas(width, height int) error {
	valid := func(tile Tile) bool {
		if tile.empty {
			return true
		}
		r := tile.tileSrc
		return r.X >= 0 && r.Y >= 0 && r.Width == rectWidth && r.Height == rectHeight &&
			r.X+r.Width <= float32(width) && r.Y+r.Height <= float32(height)
	}
	for _, layer := range *m.RenderTiles {
		for i, tile := range layer.Tiles {
			if !valid(tile) {
				return fmt.Errorf("layer %q tile %d is outside the atlas", layer.Name, i)
			}
		}
	}
	for i, prop := range m.DepthProps {
		for _, tile := range prop.tiles {
			if !valid(tile.tile) {
				return fmt.Errorf("depth prop %d is outside the atlas", i)
			}
		}
	}
	return nil
}
