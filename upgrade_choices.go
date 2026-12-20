package main

import (
	"fmt"
	"otter-survival/combat"
	"otter-survival/progression"
)

type choiceKind uint8

const (
	weaponChoice choiceKind = iota
	passiveChoice
	healingChoice
)

type upgradeChoice struct {
	kind               choiceKind
	weapon             combat.WeaponID
	passive            progression.Passive
	label, description string
}

func weaponName(id combat.WeaponID) string {
	switch id {
	case combat.PebbleLauncher:
		return "Pebble Launcher"
	case combat.OrbitingShells:
		return "Orbiting Shells"
	case combat.RiverPulse:
		return "River Pulse"
	}
	return string(id)
}

func (r *Run) eligibleChoices() []upgradeChoice {
	var pool []upgradeChoice
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		slot := r.weapons.Runtime(id)
		if slot == nil {
			pool = append(pool, upgradeChoice{kind: weaponChoice, weapon: id, label: "Acquire " + weaponName(id), description: "Add a new automatic weapon"})
		} else if slot.Level < 5 {
			pool = append(pool, upgradeChoice{kind: weaponChoice, weapon: id, label: fmt.Sprintf("%s Lv.%d", weaponName(id), slot.Level+1), description: "Improve this weapon's predefined stats"})
		}
	}
	for _, definition := range progression.PassiveDefinitions() {
		if r.passives.Rank(definition.Kind) < definition.MaxRank {
			pool = append(pool, upgradeChoice{kind: passiveChoice, passive: definition.Kind, label: fmt.Sprintf("%s %d/%d", definition.Name, r.passives.Rank(definition.Kind)+1, definition.MaxRank), description: definition.Description})
		}
	}
	return pool
}

func (r *Run) ensureChoices() {
	if r.progress.Pending <= 0 || len(r.choices) > 0 {
		return
	}
	pool := r.eligibleChoices()
	if len(pool) == 0 {
		r.choices = []upgradeChoice{{kind: healingChoice, label: "Recover 20 HP", description: "All upgrades are maxed"}}
	} else {
		indices := r.upgradeRNG.Perm(len(pool))
		for _, index := range indices[:min(3, len(indices))] {
			r.choices = append(r.choices, pool[index])
		}
	}
	r.choiceVersion++
}

func (r *Run) chooseUpgrade(index int, version uint64) bool {
	if r.progress.Pending <= 0 || version != r.choiceVersion || index < 0 || index >= len(r.choices) {
		return false
	}
	choice := r.choices[index]
	applied := false
	switch choice.kind {
	case weaponChoice:
		applied = r.weapons.Upgrade(choice.weapon)
	case passiveChoice:
		applied = r.passives.Add(choice.passive)
		if applied {
			r.applyStats()
		}
	case healingChoice:
		r.healing += r.player.Health.Heal(20)
		applied = true
	}
	if !applied {
		return false
	}
	r.progress.Resolve()
	r.choices = nil
	r.ensureChoices()
	return true
}
