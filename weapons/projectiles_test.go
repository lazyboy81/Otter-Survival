package weapons

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/collision"
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestSweptProjectileOrderingAndPiercing(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	manager := entity.NewEnemyManager(entity.NewPlayer(100, 100, entity.Otter))
	a, _ := manager.Spawn(entity.Larvae, rl.Vector2{X: 200, Y: 100}, world)
	b, _ := manager.Spawn(entity.Larvae, rl.Vector2{X: 250, Y: 100}, world)
	shot := Attack{Weapon: combat.PebbleLauncher, Origin: rl.Vector2{X: 100, Y: 120}, Direction: rl.Vector2{X: 1}, Damage: 12, Speed: 200, Range: 500, Pierce: 1}
	var bullets Projectiles
	bullets.Spawn(shot)
	world.Solids = []collision.Rect{{X: 180, Width: 2, Height: 1000}}
	if events := bullets.Update(1, world, manager.Enemies()); len(events) != 0 || len(bullets.Items()) != 0 || !a.Alive() {
		t.Fatal("swept thin wall must block before enemy damage")
	}
	world.Solids = nil
	bullets.Spawn(shot)
	events := bullets.Update(1, world, manager.Enemies())
	if len(events) != 2 || events[0].Target != a.ID || events[1].Target != b.ID || a.Alive() || b.Alive() || len(bullets.Items()) != 0 {
		t.Fatal("piercing must hit in travel order and exhaust its budget")
	}
	if events[0].Hit.Source.Weapon != combat.PebbleLauncher || !events[0].Hit.Killed {
		t.Fatal("damage attribution/death missing")
	}
}

func TestProjectileLifetimeAndSameTargetTracking(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	manager := entity.NewEnemyManager(entity.NewPlayer(100, 100, entity.Otter))
	enemy, _ := manager.Spawn(entity.Thingy, rl.Vector2{X: 100, Y: 100}, world)
	var bullets Projectiles
	bullets.Spawn(Attack{Weapon: combat.PebbleLauncher, Origin: rl.Vector2{X: 110, Y: 120}, Direction: rl.Vector2{X: 1}, Damage: 4, Speed: 1, Range: 10, Pierce: 3})
	for range 10 {
		bullets.Update(0.1, world, manager.Enemies())
	}
	if enemy.Health.Current() != 26 {
		t.Fatal("one projectile must not damage the same target repeatedly")
	}
	bullets.Update(20, world, manager.Enemies())
	if len(bullets.Items()) != 0 {
		t.Fatal("range/lifetime must expire")
	}
}
