package player

import (
	"math"
	"otter-survival/assets"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	speed              = 15
	frameCount         = 2
	size               = 24
	frameShownInSecond = 8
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

type direction string

const (
	left  direction = "left"
	right direction = "right"
)

type Player struct {
	X            float32
	Y            float32
	frameCounter int
	currentFrame int
	direction    direction
	Frames       rl.Rectangle
}

func NewPlayer(x, y float32, pt PlayerType) *Player {
	return &Player{
		X:            x,
		Y:            y,
		frameCounter: 0,
		currentFrame: 0,
		direction:    right,
		Frames:       rl.NewRectangle(0, pt.toFloat32(), size, size),
	}
}

func (p *Player) Update(dt float32) {
	p.frameCounter++

	if rl.IsKeyDown(rl.KeyA) {
		p.X -= dt * speed
		p.direction = left
	}

	if rl.IsKeyDown(rl.KeyD) {
		p.X += dt * speed
		p.direction = right
	}

	if rl.IsKeyDown(rl.KeyW) {
		p.Y -= dt * speed
	}

	if rl.IsKeyDown(rl.KeyS) {
		p.Y += dt * speed
	}
}

func (p *Player) Render() {
	if p.frameCounter > (60 / frameShownInSecond) {
		p.frameCounter = 0
		p.currentFrame++
		if p.currentFrame > frameCount {
			p.currentFrame = 0
		}

		p.Frames.X = float32(p.currentFrame * size)
	}

	if p.direction == left && p.Frames.Width >= 0 {
		p.Frames.Width = -p.Frames.Width
	} else if p.direction == right && p.Frames.Width < 0 {
		p.Frames.Width = -p.Frames.Width
	}

	renderX := float32(math.Round(float64(p.X)))
	renderY := float32(math.Round(float64(p.Y)))

	rl.DrawTextureRec(assets.GTextures["player"], p.Frames, rl.NewVector2(renderX, renderY), rl.White)
}
