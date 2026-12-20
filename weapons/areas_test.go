package weapons

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/collision"
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestShellOrbitAndPerTargetCooldown(t *testing.T) {
	player := entity.NewPlayer(100, 100, entity.Otter)
	manager := entity.NewEnemyManager(player)
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	enemy, _ := manager.Spawn(entity.Thingy, rl.Vector2{X: 132, Y: 100}, world)
	loadout := EmptyLoadout()
	loadout.Equip(combat.OrbitingShells)
	var areas Areas
	if events := areas.Update(0, loadout, player, manager.Enemies(), nil); len(events) != 1 || enemy.Health.Current() != 24 || len(areas.Shells) != 2 {
		t.Fatal("initial orbital hit failed")
	}
	if len(areas.Update(0, loadout, player, manager.Enemies(), nil)) != 0 {
		t.Fatal("shells must share the per-target cooldown")
	}
	enemy.Position = rl.Vector2{X: 100 + float32(math.Cos(0.8))*32, Y: 100 + float32(math.Sin(0.8))*32}
	if len(areas.Update(0.4, loadout, player, manager.Enemies(), nil)) != 1 {
		t.Fatal("shell cooldown did not expire")
	}
	slot := loadout.Runtime(combat.OrbitingShells)
	slot.Config.Count = 3
	slot.Config.Range = 40
	slot.Config.OrbitSpeed = 4
	areas.Update(0, loadout, player, manager.Enemies(), nil)
	if len(areas.Shells) != 3 {
		t.Fatal("orbital attributes must be configurable")
	}
}

func TestPulseHitsEachEligibleEnemyOnce(t *testing.T) {
	player := entity.NewPlayer(100, 100, entity.Otter)
	manager := entity.NewEnemyManager(player)
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	a, _ := manager.Spawn(entity.Larvae, rl.Vector2{X: 110, Y: 100}, world)
	b, _ := manager.Spawn(entity.Thingy, rl.Vector2{X: 130, Y: 100}, world)
	c, _ := manager.Spawn(entity.Wolf, rl.Vector2{X: 300, Y: 100}, world)
	var areas Areas
	events := areas.Update(0, EmptyLoadout(), player, manager.Enemies(), []Attack{{Weapon: combat.RiverPulse, Origin: rl.Vector2{X: 112, Y: 120}, Damage: 12, Range: 64}})
	if len(events) != 2 || a.Alive() || b.Health.Current() != 18 || c.Health.Current() != 20 || len(areas.Pulses) != 1 {
		t.Fatal("pulse must hit every in-radius living enemy once")
	}
}
