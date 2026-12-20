package entity

import (
	"fmt"
	"math"
	"otter-survival/assets"
	"otter-survival/collision"
	"otter-survival/combat"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Enemy struct {
	Entity
	IsBoss          bool
	ID              EnemyID
	Kind            EnemyType
	Stats           EnemyStats
	Health          combat.Health
	animation       animation
	direction       direction
	Frames          rl.Rectangle
	player          *Player
	lastSteering    rl.Vector2
	detouring       bool
	detourDirection rl.Vector2
}

func NewEnemy(x, y float32, kind EnemyType, player *Player) (*Enemy, error) {
	definition, ok := EnemyDefinitionFor(kind)
	if !ok {
		return nil, fmt.Errorf("unknown enemy type %d", kind)
	}
	if player == nil {
		return nil, fmt.Errorf("enemy requires a player target")
	}
	return &Enemy{
		Entity: Entity{
			Position: rl.NewVector2(x, y),
			Width:    playerSize,
			Height:   playerSize,
			Collider: footCollider(),
		},
		Kind:      kind,
		Stats:     definition.Stats,
		Health:    combat.NewHealth(definition.Stats.MaxHealth),
		direction: right,
		Frames:    rl.NewRectangle(0, float32(definition.SpriteRow*playerSize), playerSize, playerSize),
		player:    player,
	}, nil
}

func (e *Enemy) Update(dt float32, world collision.World) {
	e.updateWithNeighbors(dt, world, nil)
}

func (e *Enemy) updateWithNeighbors(dt float32, world collision.World, neighbors []neighbor) {
	if !e.Alive() || !e.player.Health.Alive() || dt <= 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return
	}
	direction, remaining := e.steering(world, neighbors)
	distance := min(e.Stats.Speed*dt, remaining)
	before := e.Position
	e.Move(direction.X*distance, direction.Y*distance, world)
	e.lastSteering = direction
	if direction.X < -0.01 {
		e.direction = left
	} else if direction.X > 0.01 {
		e.direction = right
	}
	e.Frames.X = e.animation.update(dt, before != e.Position)
}

func (e *Enemy) SourceFrame() rl.Rectangle {
	return facingFrame(e.Frames, e.direction)
}

func (e *Enemy) Render() {
	e.RenderTint(rl.White)
}

func (e *Enemy) RenderTint(tint rl.Color) {
	if !e.Alive() {
		return
	}
	if e.IsBoss {
		if tint == rl.White {
			tint = rl.Gold
		}
		position := e.PixelPosition()
		rl.DrawTexturePro(assets.GTextures["enemy"], e.SourceFrame(), rl.NewRectangle(position.X, position.Y, float32(e.Width), float32(e.Height)), rl.Vector2{}, 0, tint)
	} else {
		rl.DrawTextureRec(assets.GTextures["enemy"], e.SourceFrame(), e.PixelPosition(), tint)
	}
	position := e.PixelPosition()
	width := float32(e.Width - 8)
	rl.DrawRectangleRec(rl.NewRectangle(position.X+4, position.Y+float32(e.Height)+1, width, 2), rl.DarkGray)
	rl.DrawRectangleRec(rl.NewRectangle(position.X+4, position.Y+float32(e.Height)+1, width*e.Health.Current()/e.Health.Max(), 2), rl.Lime)
}

func (e *Enemy) Alive() bool { return e.Health.Alive() }

// MarkDead is an idempotent lifecycle hook for forced removal.
func (e *Enemy) MarkDead() bool {
	return e.Health.Kill()
}
