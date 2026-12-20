package main

import (
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestHUDReflectsSimulation(t *testing.T) {
	r := newRun(testWorld())
	r.elapsed = 22
	r.kills = 8
	r.progress.Add(2)
	r.player.Health.Damage(combat.Attack{Base: 13, Multiplier: 1})
	r.weapons.Upgrade(combat.PebbleLauncher)
	r.weapons.Equip(combat.OrbitingShells)
	slot := r.weapons.Runtime(combat.PebbleLauncher)
	slot.Remaining = slot.Config.Cooldown / 2
	data := r.hud()
	if data.HP != 87 || data.Kills != 8 || data.XP != 2 || data.Elapsed != 22 || data.Boss || data.Weapons[0].Level != 2 || data.Weapons[0].Ready != 0.5 || !data.Weapons[1].Continuous {
		t.Fatalf("HUD mismatch: %+v", data)
	}
	boss, err := r.enemies.SpawnBoss(0, 0, testWorld().Collision)
	if err != nil {
		t.Fatal(err)
	}
	r.boss = boss
	r.bossBrain = entity.NewBossController(boss)
	if data := r.hud(); !data.Boss || data.BossHP != 750 || data.BossState != "pursuit" {
		t.Fatal("boss not shown")
	}
	boss.MarkDead()
	if r.hud().Boss {
		t.Fatal("dead boss shown")
	}
}
func TestProgressClamped(t *testing.T) {
	for _, tc := range [][3]float32{{-1, 10, 0}, {10, 0, 0}, {20, 10, 1}, {5, 10, 0.5}, {float32(math.NaN()), 10, 0}} {
		if got := progressFraction(tc[0], tc[1]); got != tc[2] {
			t.Fatalf("bar %v = %v", tc, got)
		}
	}
}
