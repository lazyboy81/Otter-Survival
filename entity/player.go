package entity

import (
	"math"
	"otter-survival/assets"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type PlayerType float32

func (pt PlayerType) toFloat32() float32 {
	return float32(pt)
}

const (
	Coyote PlayerType = 0
	Otter  PlayerType = 25
	Mouse  PlayerType = 50
	Rabbit PlayerType = 75
)

type Player struct {
	Entity
	frameCounter int
	currentFrame int
	direction    direction
	isMoving     bool
	Frames       rl.Rectangle
}

func NewPlayer(x, y float32, pt PlayerType) *Player {
	return &Player{
		Entity: Entity{
			Position: rl.NewVector2(x, y),
			Width:    playerSize,
			Height:   playerSize,
		},
		frameCounter: 0,
		currentFrame: 0,
		direction:    right,
		isMoving:     false,
		Frames:       rl.NewRectangle(0, pt.toFloat32(), playerSize, playerSize),
	}
}

func (p *Player) Update(dt float32, width, height int) {
	p.frameCounter++

	dir := rl.Vector2{}
	p.isMoving = false
	if rl.IsKeyDown(rl.KeyA) {
		dir.X -= 1
		p.direction = left
		p.isMoving = true
	}

	if rl.IsKeyDown(rl.KeyD) {
		dir.X += 1
		p.direction = right
		p.isMoving = true
	}

	if rl.IsKeyDown(rl.KeyW) {
		dir.Y -= 1
		p.isMoving = true
	}

	if rl.IsKeyDown(rl.KeyS) {
		dir.Y += 1
		p.isMoving = true
	}

	dir = dir.Normalize()

	p.Position = p.Position.Add(dir.Scale(playerSpeed).Scale(dt))

	// Clamp to screen edges
	if p.Position.X < 0 {
		p.Position.X = 0
	}
	if p.Position.Y < 0 {
		p.Position.Y = 0
	}

	if p.Position.X+float32(p.Width) > float32(width) {
		p.Position.X = float32(width) - float32(p.Width)
	}
	if p.Position.Y+float32(p.Height) > float32(height) {
		p.Position.Y = float32(height) - float32(p.Height)
	}
}

func (p *Player) Render() {
	if p.frameCounter > (60 / playerFramesShownInSecond) {
		p.frameCounter = 0
		p.currentFrame++
		if p.currentFrame > playerFrameCount || !p.isMoving {
			p.currentFrame = 0
		}

		p.Frames.X = float32(p.currentFrame * playerSize)
	}

	if p.direction == left && p.Frames.Width >= 0 {
		p.Frames.Width = -p.Frames.Width
	} else if p.direction == right && p.Frames.Width < 0 {
		p.Frames.Width = -p.Frames.Width
	}

	renderX := float32(math.Round(float64(p.Position.X)))
	renderY := float32(math.Round(float64(p.Position.Y)))

	rl.DrawTextureRec(assets.GTextures["player"], p.Frames, rl.NewVector2(renderX, renderY), rl.White)
}
