package pickups

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math/rand"
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestDropsCollectionAndHealingCap(t *testing.T) {
	config := DefaultConfig()
	config.HealChance = 1
	system := New(config, rand.New(rand.NewSource(1)))
	player := entity.NewPlayer(100, 100, entity.Otter)
	player.Health.Damage(combat.Attack{Base: 5, Multiplier: 1})
	system.Drop(1, rl.Vector2{X: 112, Y: 120}, 3)
	system.Drop(1, rl.Vector2{}, 999)
	if len(system.Items()) != 2 {
		t.Fatal("death must drop once, with guaranteed XP and configured healing")
	}
	collected := system.Update(0, player)
	if collected.XP != 3 || collected.Healing != 5 || collected.Count != 2 || len(system.Items()) != 0 || player.Health.Current() != 100 {
		t.Fatal("collection or heal cap failed")
	}
	if system.Update(1, player).XP != 0 {
		t.Fatal("pickup collected twice")
	}
}

func TestMagnetFollowsAndSeededDrops(t *testing.T) {
	config := DefaultConfig()
	config.HealChance = 0
	player := entity.NewPlayer(100, 100, entity.Otter)
	system := New(config, rand.New(rand.NewSource(1)))
	system.Drop(1, rl.Vector2{X: 152, Y: 120}, 1)
	system.Update(0.1, player)
	if system.Items()[0].Position.X != 152 {
		t.Fatal("outside magnet radius should remain static")
	}
	player.Position.X += 10
	system.Update(0.05, player)
	before := system.Items()[0].Position.X
	player.Position.X -= 100
	system.Update(0.05, player)
	if system.Items()[0].Position.X >= before {
		t.Fatal("attracted pickup must continue following player")
	}
	for range 100 {
		system.Update(0.05, player)
	}
	if len(system.Items()) != 0 {
		t.Fatal("attracted pickup did not collect")
	}
	a, b := New(DefaultConfig(), rand.New(rand.NewSource(177))), New(DefaultConfig(), rand.New(rand.NewSource(177)))
	for id := uint64(1); id <= 100; id++ {
		a.Drop(id, rl.Vector2{}, 1)
		b.Drop(id, rl.Vector2{}, 1)
	}
	if len(a.Items()) != len(b.Items()) {
		t.Fatal("seeded loot must repeat")
	}
}
