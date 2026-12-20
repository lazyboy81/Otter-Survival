package main

import (
	"otter-survival/combat"
	"otter-survival/progression"
	"testing"
)

func TestVitalityAndEffectiveStatsDoNotCompound(t *testing.T) {
	run := newRun(testWorld())
	run.player.Health.Damage(combat.Attack{Base: 30, Multiplier: 1})
	run.passives.Add(progression.Vitality)
	run.applyStats()
	if run.player.Health.Max() != 110 || run.player.Health.Current() != 80 {
		t.Fatal("vitality must preserve missing HP")
	}
	run.applyStats()
	if run.player.Health.Current() != 80 {
		t.Fatal("recomputing must not grant repeated healing")
	}
	for _, definition := range progression.PassiveDefinitions() {
		run.passives.Add(definition.Kind)
	}
	run.applyStats()
	if run.player.MoveSpeed <= 30 || run.pickups.Config.MagnetRadius <= 32 || run.weapons.Modifiers.Damage <= 1 || run.weapons.Modifiers.AttackSpeed <= 1 || run.weapons.Modifiers.ProjectileSpeed <= 1 || run.weapons.Modifiers.Range <= 1 {
		t.Fatal("passive values are not wired into runtime mechanics")
	}
	run.player.Health.Kill()
	run.player.Health.ResizeMaximum(200)
	if run.player.Health.Alive() {
		t.Fatal("max HP upgrades must not resurrect")
	}
}
