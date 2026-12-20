package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/combat"
	"testing"
)

func TestResultSnapshotAndTerminalPrecedence(t *testing.T) {
	g := newGame(testWorld())
	g.transition(StatePlaying)
	r := g.run
	r.elapsed = 481
	r.kills = 12
	r.xp = 25
	r.healing = 7
	r.damageTaken = 9
	r.damageByWeapon[combat.PebbleLauncher] = 20
	r.won = true
	// Simultaneous terminal signals always choose defeat, even with upgrades pending.
	r.player.Health.Kill()
	r.progress.Add(100)
	g.advancePlaying(1, rl.Vector2{})
	if g.state != StateDefeat || g.run != nil {
		t.Fatal("defeat must win and release live simulation")
	}
	r.damageByWeapon[combat.PebbleLauncher] = 999
	if s := g.finish.stats; s.DamageDealt != 20 || s.DamageByWeapon[combat.PebbleLauncher] != 20 || s.Healing != 7 || s.Duration != 481 {
		t.Fatalf("snapshot changed: %+v", s)
	}
	g.transition(StatePlaying)
	if g.run.snapshot().DamageDealt != 0 || g.run.damageTaken != 0 || g.run.healing != 0 {
		t.Fatal("statistics leaked")
	}
	g.run.won = true
	g.advancePlaying(1, rl.Vector2{})
	if g.state != StateVictory {
		t.Fatal("living boss victor must win")
	}
	before := g.finish.stats
	g.advancePlaying(10, rl.Vector2{})
	if g.finish.stats.Duration != before.Duration {
		t.Fatal("terminal simulation advanced")
	}
	if !g.transition(StateMenu) || g.run != nil {
		t.Fatal("menu navigation failed")
	}
}
