package entity

import (
	"fmt"
	"otter-survival/assets"
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Enemy struct {
	Entity
	ID        EnemyID
	Kind      EnemyType
	Stats     EnemyStats
	dead      bool
	animation animation
	direction direction
	Frames    rl.Rectangle
	player    *Player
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
		direction: right,
		Frames:    rl.NewRectangle(0, float32(definition.SpriteRow*playerSize), playerSize, playerSize),
		player:    player,
	}, nil
}

func (e *Enemy) Update(dt float32, world collision.World) {
	if !e.Alive() {
		return
	}
	moving := e.player.Position.Distance(e.Position) > playerSize
	if moving {
		dir := rl.Vector2Subtract(e.player.Position, e.Position)
		accelerate := rl.Vector2Scale(rl.Vector2Normalize(dir), e.Stats.Speed*dt)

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
	if !e.Alive() {
		return
	}
	rl.DrawTextureRec(assets.GTextures["enemy"], e.SourceFrame(), e.PixelPosition(), rl.White)
}

func (e *Enemy) Alive() bool { return !e.dead }

// MarkDead is idempotent. The health/damage system will call this on death;
// MaxHealth is only a definition value until that system is implemented.
func (e *Enemy) MarkDead() bool {
	if e.dead {
		return false
	}
	e.dead = true
	return true
}
