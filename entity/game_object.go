package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Entity struct {
	Position      rl.Vector2
	Width, Height int
}

type GameObject struct {
	Entity
	texture                              rl.Texture2D
	frame                                int
	IsSolid, Collidable, Consumable, hit bool
	OnCollide, OnConsume                 func(g *GameObject, target *Entity)
}

func (g *GameObject) Collides(target *Entity) {
	if g.Collidable && g.IsSolid {
		objectIsToTheRightOfTarget := g.Position.X > target.Position.X+float32(target.Width)
		objectIsToTheLeftOfTarget := g.Position.X+float32(target.Width) > target.Position.X
		objectIsBelowTarget := g.Position.Y > target.Position.Y+float32(target.Height)
		objectIsAboveTarget := g.Position.Y+float32(target.Height) > target.Position.Y

		if !(objectIsToTheRightOfTarget || objectIsToTheLeftOfTarget || objectIsAboveTarget || objectIsBelowTarget) {
			g.OnCollide(g, target)
		}
	}
}

func (g *GameObject) Update(dt float32) {

}

func (g *GameObject) Render(camera *rl.Camera2D) {
	screenCoordinates := rl.GetWorldToScreen2D(g.Position, *camera)

	rl.DrawRectangleLinesEx(rl.NewRectangle(screenCoordinates.X, screenCoordinates.Y, float32(g.Width), float32(g.Height)), 0, rl.White)
}
