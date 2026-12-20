package entity

import (
	"math"
	"otter-survival/collision"
	"otter-survival/combat"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Entity struct {
	Position      rl.Vector2
	Width, Height int
	// Collider is local to the sprite origin; it is independent of sprite size.
	Collider     collision.Rect
	CombatRadius float32
}

func (e Entity) CombatBounds() combat.Circle {
	body := e.CollisionBounds()
	radius := e.CombatRadius
	if radius <= 0 {
		radius = 6
	}
	return combat.Circle{X: body.X + body.Width/2, Y: body.Y + body.Height/2, Radius: radius}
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

func (e Entity) PixelPosition() rl.Vector2 {
	return rl.NewVector2(float32(math.Round(float64(e.Position.X))), float32(math.Round(float64(e.Position.Y))))
}
