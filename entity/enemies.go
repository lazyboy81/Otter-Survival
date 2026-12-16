package entity

import (
	"math"
	"otter-survival/assets"
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type EnemyType float32

func (et EnemyType) toFloat32() float32 {
	return float32(et)
}

const (
	Larvae EnemyType = iota * 25
	Fly
	Thingy
	Wolf
)

type Enemy struct {
	Entity
	frameCounter int
	currentFrame int
	direction    direction
	Frames       rl.Rectangle
	player       *Player
}

func NewEnemy(x, y float32, et EnemyType, player *Player) *Enemy {
	return &Enemy{
		Entity: Entity{
			Position: rl.NewVector2(x, y),
			Width:    playerSize,
			Height:   playerSize,
			Collider: footCollider(),
		},
		frameCounter: 0,
		currentFrame: 0,
		direction:    right,
		Frames:       rl.NewRectangle(0, et.toFloat32(), playerSize, playerSize),
		player:       player,
	}
}

func (e *Enemy) Update(dt float32, world collision.World) {
	e.frameCounter++

	if e.player.Position.Distance(e.Position) > playerSize {
		dir := rl.Vector2Subtract(e.player.Position, e.Position)
		accelerate := rl.Vector2Scale(rl.Vector2Normalize(dir), playerSpeed*dt)

		if accelerate.X < 0 {
			e.direction = left
		} else {
			e.direction = right
		}

		e.Move(accelerate.X, accelerate.Y, world)
	}
}

func (e *Enemy) Render() {
	if e.frameCounter > (60 / playerFramesShownInSecond) {
		e.frameCounter = 0
		e.currentFrame++
		if e.currentFrame > playerFrameCount {
			e.currentFrame = 0
		}

		e.Frames.X = float32(e.currentFrame * playerSize)
	}

	if e.direction == left && e.Frames.Width >= 0 {
		e.Frames.Width = -e.Frames.Width
	} else if e.direction == right && e.Frames.Width < 0 {
		e.Frames.Width = -e.Frames.Width
	}

	renderX := float32(math.Round(float64(e.Position.X)))
	renderY := float32(math.Round(float64(e.Position.Y)))

	rl.DrawTextureRec(assets.GTextures["enemy"], e.Frames, rl.NewVector2(renderX, renderY), rl.White)
}
