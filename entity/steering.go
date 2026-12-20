package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/collision"
	"otter-survival/combat"
)

type neighbor struct {
	id   EnemyID
	body combat.Circle
}

// steering uses a snapshot of neighbors so movement order does not change inputs.
// It probes a small fixed set of headings; it does not build a navigation graph.
func (e *Enemy) steering(world collision.World, neighbors []neighbor) (rl.Vector2, float32) {
	body, target := e.CombatBounds(), e.player.CombatBounds()
	goal := rl.Vector2{X: target.X - body.X, Y: target.Y - body.Y}
	distance := goal.Length()
	if math.IsNaN(float64(distance)) || math.IsInf(float64(distance), 0) {
		return rl.Vector2{}, 0
	}
	stop := (body.Radius + target.Radius) * 0.85
	pursuit := rl.Vector2{}
	if distance > stop {
		pursuit = goal.Normalize()
	}
	separation := rl.Vector2{}
	count := float32(0)
	for _, other := range neighbors {
		if other.id == e.ID {
			continue
		}
		dx, dy := body.X-other.body.X, body.Y-other.body.Y
		d2 := dx*dx + dy*dy
		if d2 >= 18*18 {
			continue
		}
		if d2 < 0.0001 {
			if e.ID < other.id {
				separation.X--
			} else {
				separation.X++
			}
		} else {
			d := float32(math.Sqrt(float64(d2)))
			strength := (18 - d) / 18
			separation.X += dx / d * strength
			separation.Y += dy / d * strength
		}
		count++
	}
	if count > 0 {
		separation = separation.Scale(1 / count)
	}
	desired := pursuit.Add(separation.Scale(1.5)).Normalize()
	if desired.X == 0 && desired.Y == 0 {
		return desired, 0
	}
	lookahead := max(float32(8), min(float32(24), e.Stats.Speed*0.4))
	side := float64(1)
	if e.ID%2 == 0 {
		side = -1
	}
	probe := world.Move(e.SpriteBounds(), e.Collider, desired.X*lookahead, desired.Y*lookahead)
	blockedX := math.Abs(float64(probe.X-e.Position.X-desired.X*lookahead)) > 0.02
	blockedY := math.Abs(float64(probe.Y-e.Position.Y-desired.Y*lookahead)) > 0.02
	if !blockedX && !blockedY {
		e.detouring = false
	} else {
		if !e.detouring {
			e.detouring = true
			if blockedX {
				e.detourDirection = rl.Vector2{Y: float32(side)}
			} else {
				e.detourDirection = rl.Vector2{X: float32(side)}
			}
		}
		for tries := 0; tries < 2; tries++ {
			direction := e.detourDirection
			position := world.Move(e.SpriteBounds(), e.Collider, direction.X*lookahead, direction.Y*lookahead)
			fit := ((position.X-e.Position.X)*direction.X + (position.Y-e.Position.Y)*direction.Y) / lookahead
			if fit > 0.9 {
				return direction, float32(math.Inf(1))
			}
			e.detourDirection = e.detourDirection.Scale(-1)
		}
	}
	best, bestScore := rl.Vector2{}, float32(-10)
	for _, angle := range []float64{0, side * 45, -side * 45, side * 90, -side * 90, side * 135, -side * 135, 180} {
		sin, cos := math.Sincos(angle * math.Pi / 180)
		direction := rl.Vector2{X: desired.X*float32(cos) - desired.Y*float32(sin), Y: desired.X*float32(sin) + desired.Y*float32(cos)}
		probe := world.Move(e.SpriteBounds(), e.Collider, direction.X*lookahead, direction.Y*lookahead)
		fit := max(float32(0), ((probe.X-e.Position.X)*direction.X+(probe.Y-e.Position.Y)*direction.Y)/lookahead)
		score := fit*2 + (direction.X*desired.X+direction.Y*desired.Y)*0.4 + (direction.X*e.lastSteering.X+direction.Y*e.lastSteering.Y)*0.06
		if fit > 0.01 && score > bestScore {
			best, bestScore = direction, score
		}
	}
	remaining := float32(math.Inf(1))
	if count == 0 && distance > stop {
		remaining = distance - stop
	}
	return best, remaining
}
