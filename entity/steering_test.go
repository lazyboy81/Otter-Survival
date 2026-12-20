package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/collision"
	"testing"
)

func TestLocalAvoidanceAroundWall(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 500, Height: 400}, Solids: []collision.Rect{{X: 200, Y: 100, Width: 20, Height: 180}}}
	target := NewPlayer(300, 180, Otter)
	manager := NewEnemyManager(target)
	enemy, err := manager.Spawn(Fly, rl.Vector2{X: 100, Y: 180}, world)
	if err != nil {
		t.Fatal(err)
	}
	for range 1800 {
		manager.Update(1.0/60, world)
		if !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) || math.IsNaN(float64(enemy.Position.X)) {
			t.Fatal("invalid steering placement")
		}
	}
	if enemy.Position.Distance(target.Position) > 15 {
		t.Fatalf("enemy did not navigate around the common obstacle: %+v", enemy.Position)
	}
}

func TestSeparationAndCoincidentTarget(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 500, Height: 400}}
	target := NewPlayer(250, 200, Otter)
	manager := NewEnemyManager(target)
	a, _ := manager.Spawn(Larvae, target.Position, world)
	b, _ := manager.Spawn(Larvae, target.Position, world)
	for range 120 {
		manager.Update(1.0/60, world)
	}
	if a.Position.Distance(b.Position) < 8 {
		t.Fatalf("coincident neighbors did not separate: %+v %+v", a.Position, b.Position)
	}
	solo, _ := NewEnemy(target.Position.X, target.Position.Y, Wolf, target)
	for range 100 {
		solo.Update(1.0/60, world)
	}
	if solo.Position != target.Position || math.IsNaN(float64(solo.Position.X)) {
		t.Fatal("coincident target must be stable and finite")
	}
}
