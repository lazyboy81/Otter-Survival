package weapons

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
)

type Pulse struct {
	Origin            rl.Vector2
	Radius, Remaining float32
}
type Areas struct {
	angle     float64
	cooldowns map[entity.EnemyID]float32
	Shells    []combat.Circle
	Pulses    []Pulse
}

func (a *Areas) Update(dt float32, loadout *Loadout, player *entity.Player, enemies []*entity.Enemy, attacks []Attack) []HitEvent {
	if !player.Health.Alive() || dt < 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return nil
	}
	if a.cooldowns == nil {
		a.cooldowns = make(map[entity.EnemyID]float32)
	}
	for id, remaining := range a.cooldowns {
		remaining -= dt
		if remaining <= 0 {
			delete(a.cooldowns, id)
		} else {
			a.cooldowns[id] = remaining
		}
	}
	kept := a.Pulses[:0]
	for _, pulse := range a.Pulses {
		pulse.Remaining -= dt
		if pulse.Remaining > 0 {
			kept = append(kept, pulse)
		}
	}
	a.Pulses = kept
	a.Shells = a.Shells[:0]
	var events []HitEvent
	if runtime := loadout.Runtime(combat.OrbitingShells); runtime != nil {
		definition := Effective(runtime.Config, loadout.Modifiers)
		a.angle = math.Mod(a.angle+float64(dt*definition.OrbitSpeed), 2*math.Pi)
		body := player.CombatBounds()
		for i := 0; i < max(1, definition.Count); i++ {
			angle := a.angle + 2*math.Pi*float64(i)/float64(max(1, definition.Count))
			shell := combat.Circle{X: body.X + float32(math.Cos(angle))*definition.Range, Y: body.Y + float32(math.Sin(angle))*definition.Range, Radius: 4}
			a.Shells = append(a.Shells, shell)
			for _, enemy := range enemies {
				if enemy.Alive() && a.cooldowns[enemy.ID] <= 0 && shell.Overlaps(enemy.CombatBounds()) {
					event := damageEnemy(enemy, combat.OrbitingShells, definition.Damage)
					if event.Hit.Amount > 0 {
						events = append(events, event)
						a.cooldowns[enemy.ID] = definition.Cooldown
					}
				}
			}
		}
	}
	for _, attack := range attacks {
		if attack.Weapon != combat.RiverPulse {
			continue
		}
		area := combat.Circle{X: attack.Origin.X, Y: attack.Origin.Y, Radius: attack.Range}
		for _, enemy := range enemies {
			if enemy.Alive() && area.Overlaps(enemy.CombatBounds()) {
				event := damageEnemy(enemy, combat.RiverPulse, attack.Damage)
				if event.Hit.Amount > 0 {
					events = append(events, event)
				}
			}
		}
		a.Pulses = append(a.Pulses, Pulse{Origin: attack.Origin, Radius: attack.Range, Remaining: 0.3})
	}
	return events
}
