package main

import (
	"otter-survival/combat"
	"otter-survival/progression"
	"testing"
)

func TestDistinctEligibleChoicesAndSequentialTokens(t *testing.T) {
	run := newRun(testWorld())
	run.progress.Add(20)
	run.ensureChoices()
	if len(run.choices) != 3 {
		t.Fatal("expected three choices")
	}
	for i, choice := range run.choices {
		for _, other := range run.choices[:i] {
			if choice.kind == other.kind && choice.weapon == other.weapon && choice.passive == other.passive {
				t.Fatal("duplicate choice")
			}
		}
	}
	version := run.choiceVersion
	if !run.chooseUpgrade(0, version) || run.progress.Pending != 1 {
		t.Fatal("first queued choice failed")
	}
	if run.chooseUpgrade(0, version) || run.progress.Pending != 1 {
		t.Fatal("stale selection consumed the next level")
	}
	if !run.chooseUpgrade(0, run.choiceVersion) || run.progress.Pending != 0 || run.chooseUpgrade(0, run.choiceVersion) {
		t.Fatal("selection must resolve once")
	}
	if run.elapsed != 0 {
		t.Fatal("choices must not advance gameplay time")
	}
}

func TestCappedPoolHealingFallbackAndReplay(t *testing.T) {
	a, b := newRun(testWorld()), newRun(testWorld())
	a.progress.Add(5)
	b.progress.Add(5)
	a.ensureChoices()
	b.ensureChoices()
	for i := range a.choices {
		if a.choices[i] != b.choices[i] {
			t.Fatal("seeded pool sampling changed")
		}
	}
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		for a.weapons.Upgrade(id) {
		}
	}
	for _, definition := range progression.PassiveDefinitions() {
		for a.passives.Add(definition.Kind) {
		}
	}
	a.applyStats()
	a.choices = nil
	a.ensureChoices()
	if len(a.choices) != 1 || a.choices[0].kind != healingChoice {
		t.Fatal("empty capped pool must offer healing")
	}
	a.player.Health.Damage(combat.Attack{Base: 30, Multiplier: 1})
	before := a.player.Health.Current()
	if !a.chooseUpgrade(0, a.choiceVersion) || a.player.Health.Current() != before+20 {
		t.Fatal("healing fallback failed")
	}
}
