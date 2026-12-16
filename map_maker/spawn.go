package map_maker

import "otter-survival/collision"

// FindSpawn prefers the requested position, then the nearest clear tile origin.
// It returns false when no candidate fits, rather than placing an actor in a wall.
func (m *WorldMap) FindSpawn(sprite, hitbox collision.Rect) (collision.Rect, bool) {
	if m.Collision.CanPlace(sprite, hitbox) {
		return sprite, true
	}
	if m.TileWidth <= 0 || m.TileHeight <= 0 {
		return collision.Rect{}, false
	}
	var best collision.Rect
	var bestDistance float32
	found := false
	for y := m.Collision.Bounds.Y; y+sprite.Height <= m.Collision.Bounds.Bottom(); y += float32(m.TileHeight) {
		for x := m.Collision.Bounds.X; x+sprite.Width <= m.Collision.Bounds.Right(); x += float32(m.TileWidth) {
			candidate := collision.Rect{X: x, Y: y, Width: sprite.Width, Height: sprite.Height}
			if !m.Collision.CanPlace(candidate, hitbox) {
				continue
			}
			dx, dy := x-sprite.X, y-sprite.Y
			distance := dx*dx + dy*dy
			if !found || distance < bestDistance {
				best, bestDistance, found = candidate, distance, true
			}
		}
	}
	return best, found
}
