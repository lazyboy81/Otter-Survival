package entity

import (
	"otter-survival/assets"
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type EnemyType float32

func (et EnemyType) toFloat32() float32 {
	return float32(et)
}

const (
	Larvae EnemyType = iota * 24
	Fly
	Thingy
	Wolf
)

type Enemy struct {
	Entity
	animation animation
	direction direction
	Frames    rl.Rectangle
	player    *Player
}

func NewEnemy(x, y float32, et EnemyType, player *Player) *Enemy {
	return &Enemy{
		Entity: Entity{
			Position: rl.NewVector2(x, y),
			Width:    playerSize,
			Height:   playerSize,
			Collider: footCollider(),
		},
		direction: right,
		Frames:    rl.NewRectangle(0, et.toFloat32(), playerSize, playerSize),
		player:    player,
	}
}

func (e *Enemy) Update(dt float32, world collision.World) {
	moving := e.player.Position.Distance(e.Position) > playerSize
	if moving {
		dir := rl.Vector2Subtract(e.player.Position, e.Position)
		accelerate := rl.Vector2Scale(rl.Vector2Normalize(dir), playerSpeed*dt)

		if accelerate.X < 0 {
			e.direction = left
		} else {
			e.direction = right
		}

		e.Move(accelerate.X, accelerate.Y, world)
	}
	e.Frames.X = e.animation.update(dt, moving)
}

func (e *Enemy) SourceFrame() rl.Rectangle {
	return facingFrame(e.Frames, e.direction)
}

func (e *Enemy) Render() {
	rl.DrawTextureRec(assets.GTextures["enemy"], e.SourceFrame(), e.PixelPosition(), rl.White)
}
