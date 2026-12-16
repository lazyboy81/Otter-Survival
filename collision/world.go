// Package collision provides deterministic geometry without input or rendering.
package collision

import "math"

type Rect struct {
	X, Y, Width, Height float32
}

func (r Rect) Right() float32  { return r.X + r.Width }
func (r Rect) Bottom() float32 { return r.Y + r.Height }

func (r Rect) Valid() bool { return r.Width > 0 && r.Height > 0 }

// Overlaps excludes edge contact: an actor resting against a wall is not inside it.
func (r Rect) Overlaps(other Rect) bool {
	return r.Valid() && other.Valid() &&
		r.X < other.Right() && r.Right() > other.X &&
		r.Y < other.Bottom() && r.Bottom() > other.Y
}

func (r Rect) Contains(other Rect) bool {
	return r.Valid() && other.Valid() &&
		other.X >= r.X && other.Y >= r.Y &&
		other.Right() <= r.Right() && other.Bottom() <= r.Bottom()
}

// At converts a local hitbox into world coordinates using the sprite's origin.
func (r Rect) At(x, y float32) Rect {
	return Rect{X: x + r.X, Y: y + r.Y, Width: r.Width, Height: r.Height}
}

type World struct {
	Bounds Rect
	Solids []Rect
}

// CanPlace checks a proposed sprite position, using its local hitbox for solids.
// It is also the spawn-validity query: callers should never spawn inside a solid.
func (w World) CanPlace(sprite, hitbox Rect) bool {
	if !w.Bounds.Contains(sprite) ||
		!(Rect{Width: sprite.Width, Height: sprite.Height}).Contains(hitbox) {
		return false
	}
	body := hitbox.At(sprite.X, sprite.Y)
	for _, solid := range w.Solids {
		if body.Overlaps(solid) {
			return false
		}
	}
	return true
}

// Move resolves X first, then Y, allowing the unblocked axis to slide along walls.
// It sweeps against crossed faces rather than testing only the destination, so a
// large step cannot jump through a thin wall. The starting placement must be valid;
// invalid starts are left untouched rather than being teleported through geometry.
func (w World) Move(sprite, hitbox Rect, dx, dy float32) Rect {
	if !w.CanPlace(sprite, hitbox) {
		return sprite
	}
	x := max(w.Bounds.X, min(sprite.X+dx, beforeFace(w.Bounds.Right(), 0, sprite.Width)))
	body := hitbox.At(sprite.X, sprite.Y)
	for _, solid := range w.Solids {
		if !solid.Valid() || body.Y >= solid.Bottom() || body.Bottom() <= solid.Y {
			continue
		}
		if dx > 0 && body.Right() <= solid.X {
			x = min(x, beforeFace(solid.X, hitbox.X, hitbox.Width))
		} else if dx < 0 && body.X >= solid.Right() {
			x = max(x, afterFace(solid.Right(), hitbox.X))
		}
	}
	sprite.X = x

	y := max(w.Bounds.Y, min(sprite.Y+dy, beforeFace(w.Bounds.Bottom(), 0, sprite.Height)))
	body = hitbox.At(sprite.X, sprite.Y)
	for _, solid := range w.Solids {
		if !solid.Valid() || body.X >= solid.Right() || body.Right() <= solid.X {
			continue
		}
		if dy > 0 && body.Bottom() <= solid.Y {
			y = min(y, beforeFace(solid.Y, hitbox.Y, hitbox.Height))
		} else if dy < 0 && body.Y >= solid.Bottom() {
			y = max(y, afterFace(solid.Bottom(), hitbox.Y))
		}
	}
	sprite.Y = y
	return sprite
}

// Match the exact float32 operations used by Rect.At and Right/Bottom. If a
// rounded contact would penetrate the face, step outward by one representable
// coordinate until it is clear. Integer contacts need no correction or gap.
func beforeFace(face, offset, size float32) float32 {
	origin := face - offset - size
	for origin+offset+size > face {
		origin = math.Nextafter32(origin, float32(math.Inf(-1)))
	}
	return origin
}

func afterFace(face, offset float32) float32 {
	origin := face - offset
	for origin+offset < face {
		origin = math.Nextafter32(origin, float32(math.Inf(1)))
	}
	return origin
}
