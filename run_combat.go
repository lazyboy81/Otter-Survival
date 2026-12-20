package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/combat"
	"otter-survival/entity"
)

type DeathRecord struct {
	EnemyID  entity.EnemyID
	Position rl.Vector2
	XP       int
	Weapon   combat.WeaponID
	At       float32
}

func (r *Run) recordHits() {
	for _, event := range r.hits {
		if event.Hit.Killed && r.deadIDs[event.Target] {
			continue
		}
		r.damageByWeapon[event.Hit.Source.Weapon] += event.Hit.Amount
		if !event.Hit.Killed {
			continue
		}
		r.deadIDs[event.Target] = true
		r.kills++
		r.deaths = append(r.deaths, DeathRecord{EnemyID: event.Target, Position: event.Position, XP: event.XP, Weapon: event.Hit.Source.Weapon, At: r.elapsed})
	}
}
