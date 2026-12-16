package entity

import (
	"testing"

	"otter-survival/collision"
)

func TestPlayerAndEnemyShareWorldResolution(t *testing.T) {
	world := collision.World{
		Bounds: collision.Rect{Width: 100, Height: 100},
		Solids: []collision.Rect{{X: 50, Width: 10, Height: 100}},
	}
	player := NewPlayer(10, 20, Otter)
	player.Move(500, 10, world)
	if player.Position.X != 32 || player.Position.Y != 30 || !world.CanPlace(player.SpriteBounds(), player.Collider) {
		t.Fatalf("player must slide with its feet against the wall: %+v", player.Position)
	}
	target := NewPlayer(80, 20, Otter)
	enemy, err := NewEnemy(10, 20, Larvae, target)
	if err != nil {
		t.Fatal(err)
	}
	enemy.Update(10, world)
	if enemy.Position.X != 32 || enemy.Position.Y != 20 || !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
		t.Fatalf("enemy pursuit must stop at the same wall: %+v", enemy.Position)
	}
	world.Solids = nil
	player.Move(-500, -500, world)
	if player.Position.X != 0 || player.Position.Y != 0 {
		t.Fatal("player's full sprite must remain inside map bounds")
	}
	target.Position.X = 1000
	enemy.Update(100, world)
	if enemy.Position.X != 76 || !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
		t.Fatalf("enemy's full sprite must remain inside map bounds: %+v", enemy.Position)
	}
}
