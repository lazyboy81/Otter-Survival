package entity

import (
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Entity struct {
	Position      rl.Vector2
	Width, Height int
	// Collider is local to the sprite origin; it is independent of sprite size.
	Collider collision.Rect
}

func footCollider() collision.Rect {
	return collision.Rect{X: 6, Y: 16, Width: 12, Height: 8}
}

func (e Entity) SpriteBounds() collision.Rect {
	return collision.Rect{X: e.Position.X, Y: e.Position.Y, Width: float32(e.Width), Height: float32(e.Height)}
}

func (e Entity) CollisionBounds() collision.Rect {
	return e.Collider.At(e.Position.X, e.Position.Y)
}

func (e *Entity) Move(dx, dy float32, world collision.World) {
	resolved := world.Move(e.SpriteBounds(), e.Collider, dx, dy)
	e.Position.X, e.Position.Y = resolved.X, resolved.Y
}
