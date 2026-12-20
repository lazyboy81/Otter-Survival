package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/weapons"
	"testing"
)

func TestCombatSandboxAndUniqueDeaths(t *testing.T) {
	world := testWorld()
	run := newRun(world)
	run.weapons.Equip(combat.OrbitingShells)
	run.weapons.Equip(combat.RiverPulse)
	p := run.player.Position
	a, _ := run.enemies.Spawn(entity.Larvae, rl.Vector2{X: p.X + 20, Y: p.Y}, world.Collision)
	run.enemies.Spawn(entity.Thingy, rl.Vector2{X: p.X + 32, Y: p.Y}, world.Collision)
	run.Step(0.1, rl.Vector2{}, world)
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		if run.damageByWeapon[id] <= 0 {
			t.Fatalf("sandbox did not apply %s damage", id)
		}
	}
	if a.Alive() || run.kills != 1 || len(run.deaths) != 1 || run.deaths[0].EnemyID != a.ID {
		t.Fatal("death integration or deferred removal failed")
	}
	before := run.kills
	run.hits = []weapons.HitEvent{{Target: a.ID, Hit: combat.Hit{Amount: 4, Killed: true, Source: combat.Source{Weapon: combat.RiverPulse}}}}
	run.recordHits()
	if run.kills != before || len(run.deaths) != 1 {
		t.Fatal("duplicate death record accepted")
	}
}

func TestLethalWeaponPreventsContactAndDeadRunStopsCombat(t *testing.T) {
	world := testWorld()
	run := newRun(world)
	enemy, _ := run.enemies.Spawn(entity.Larvae, run.player.Position, world.Collision)
	enemy.Health = combat.NewHealth(1)
	run.Step(0, rl.Vector2{}, world)
	if run.player.Health.Current() != 100 || run.kills != 1 {
		t.Fatal("enemy killed this frame must not deal contact damage")
	}
	run.player.Health.Kill()
	remaining := run.weapons.Runtime(combat.PebbleLauncher).Remaining
	run.Step(10, rl.Vector2{}, world)
	if run.weapons.Runtime(combat.PebbleLauncher).Remaining != remaining || len(run.deaths) != 0 {
		t.Fatal("dead run must stop combat and not replay death records")
	}
}
