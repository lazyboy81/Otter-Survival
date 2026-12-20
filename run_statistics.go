package main

import "otter-survival/combat"

// Results own a copy: discarding or restarting a run cannot change its totals.
type RunStatistics struct {
	Duration       float32                     `json:"duration"`
	Level          int                         `json:"level"`
	Kills          int                         `json:"kills"`
	XP             float64                     `json:"xp"`
	Healing        float32                     `json:"healing"`
	DamageDealt    float32                     `json:"damage_dealt"`
	DamageTaken    float32                     `json:"damage_taken"`
	DamageByWeapon map[combat.WeaponID]float32 `json:"damage_by_weapon"`
}

func (r *Run) snapshot() RunStatistics {
	s := RunStatistics{Duration: r.elapsed, Level: r.progress.Level, Kills: r.kills, XP: r.xp, Healing: r.healing, DamageTaken: r.damageTaken, DamageByWeapon: make(map[combat.WeaponID]float32)}
	for id, amount := range r.damageByWeapon {
		s.DamageByWeapon[id] = amount
		s.DamageDealt += amount
	}
	return s
}
