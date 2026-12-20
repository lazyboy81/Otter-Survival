package entity

import (
	"otter-survival/assets"
	"otter-survival/collision"
	"otter-survival/combat"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type PlayerType float32

func (pt PlayerType) toFloat32() float32 {
	return float32(pt)
}

const (
	Coyote PlayerType = 0
	Otter  PlayerType = 24
	Mouse  PlayerType = 48
	Rabbit PlayerType = 72
)

type Player struct {
	Entity
	Health    combat.Health
	animation animation
	direction direction
	isMoving  bool
	Frames    rl.Rectangle
}

func NewPlayer(x, y float32, pt PlayerType) *Player {
	return &Player{
		Entity: Entity{
			Position: rl.NewVector2(x, y),
			Width:    playerSize,
			Height:   playerSize,
			Collider: footCollider(),
		},
		direction: right,
		Health:    combat.NewHealth(100),
		isMoving:  false,
		Frames:    rl.NewRectangle(0, pt.toFloat32(), playerSize, playerSize),
	}
}

// Update consumes movement intent, not keyboard state, so the game and CLI share it.
func (p *Player) Update(dt float32, dir rl.Vector2, world collision.World) {
	if !p.Health.Alive() {
		return
	}
	p.isMoving = dir.X != 0 || dir.Y != 0
	if dir.X < 0 {
		p.direction = left
	} else if dir.X > 0 {
		p.direction = right
	}

	dir = dir.Normalize()

	delta := dir.Scale(playerSpeed * dt)
	p.Move(delta.X, delta.Y, world)
	p.Frames.X = p.animation.update(dt, p.isMoving)
}

func (p *Player) SourceFrame() rl.Rectangle {
	return facingFrame(p.Frames, p.direction)
}

func (p *Player) Render() {
	rl.DrawTextureRec(assets.GTextures["player"], p.SourceFrame(), p.PixelPosition(), rl.White)
}
