package main

import "otter-survival/weapons"

func (r *Run) applyStats() {
	stats := r.passives.Stats()
	r.player.MoveSpeed = stats.MoveSpeed
	r.player.Health.ResizeMaximum(stats.MaxHP)
	r.pickups.Config.MagnetRadius = stats.MagnetRadius
	r.weapons.Modifiers = weapons.Modifiers{Damage: stats.Damage, AttackSpeed: stats.AttackSpeed, Range: stats.Area, ProjectileSpeed: stats.ProjectileSpeed}
}
