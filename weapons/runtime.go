// Package weapons separates definitions, effective stats, and per-run timers.
package weapons

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
)

type Definition struct {
	ID                             combat.WeaponID
	Damage, Cooldown, Range, Speed float32
	Pierce                         int
	Count                          int
	OrbitSpeed                     float32
}

func DefinitionFor(id combat.WeaponID) (Definition, bool) {
	switch id {
	case combat.PebbleLauncher:
		return Definition{ID: id, Damage: 8, Cooldown: 0.8, Range: 160, Speed: 180, Count: 1}, true
	case combat.OrbitingShells:
		return Definition{ID: id, Damage: 6, Cooldown: 0.4, Range: 32, Count: 2, OrbitSpeed: 2}, true
	case combat.RiverPulse:
		return Definition{ID: id, Damage: 12, Cooldown: 3, Range: 64}, true
	}
	return Definition{}, false
}

type Modifiers struct{ Damage, AttackSpeed, Range, ProjectileSpeed float32 }

func DefaultModifiers() Modifiers {
	return Modifiers{Damage: 1, AttackSpeed: 1, Range: 1, ProjectileSpeed: 1}
}

func positive(value float32) float32 {
	if value <= 0 || math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
		return 1
	}
	return min(value, 100)
}

func Effective(base Definition, modifiers Modifiers) Definition {
	base.Damage *= positive(modifiers.Damage)
	base.Cooldown = max(float32(0.04), base.Cooldown/positive(modifiers.AttackSpeed))
	base.Range *= positive(modifiers.Range)
	base.Speed *= positive(modifiers.ProjectileSpeed)
	return base
}

type Attack struct {
	Weapon               combat.WeaponID
	Origin, Direction    rl.Vector2
	Target               entity.EnemyID
	Damage, Range, Speed float32
	Pierce               int
}

type Runtime struct {
	ID        combat.WeaponID
	Level     int
	Remaining float32
	Config    Definition
}
type Loadout struct {
	slots     []*Runtime
	Modifiers Modifiers
}

func NewLoadout() *Loadout {
	loadout := EmptyLoadout()
	loadout.Equip(combat.PebbleLauncher)
	return loadout
}

func EmptyLoadout() *Loadout { return &Loadout{Modifiers: DefaultModifiers()} }

func (l *Loadout) Equip(id combat.WeaponID) bool {
	definition, ok := DefinitionFor(id)
	if !ok || l.Runtime(id) != nil {
		return false
	}
	l.slots = append(l.slots, &Runtime{ID: id, Level: 1, Config: definition})
	return true
}

func (l *Loadout) Runtime(id combat.WeaponID) *Runtime {
	for _, slot := range l.slots {
		if slot.ID == id {
			return slot
		}
	}
	return nil
}

func (l *Loadout) Slots() []*Runtime { return l.slots }

func Nearest(origin rl.Vector2, radius float32, enemies []*entity.Enemy) *entity.Enemy {
	var best *entity.Enemy
	bestDistance := radius * radius
	for _, enemy := range enemies {
		if !enemy.Alive() {
			continue
		}
		body := enemy.CombatBounds()
		dx, dy := body.X-origin.X, body.Y-origin.Y
		distance := dx*dx + dy*dy
		if distance <= bestDistance && (best == nil || distance < bestDistance || enemy.ID < best.ID) {
			best, bestDistance = enemy, distance
		}
	}
	return best
}

func (l *Loadout) Update(dt float32, player *entity.Player, enemies []*entity.Enemy) []Attack {
	if !player.Health.Alive() || dt < 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return nil
	}
	body := player.CombatBounds()
	origin := rl.Vector2{X: body.X, Y: body.Y}
	var attacks []Attack
	for _, slot := range l.slots {
		if slot.ID == combat.OrbitingShells {
			continue
		}
		base := slot.Config
		// Remaining stores base-time work, so a speed change applies immediately.
		slot.Remaining = max(0, slot.Remaining-dt*positive(l.Modifiers.AttackSpeed))
		if slot.Remaining > 0 {
			continue
		}
		effective := Effective(base, l.Modifiers)
		target := Nearest(origin, effective.Range, enemies)
		if target == nil {
			continue
		}
		targetBody := target.CombatBounds()
		direction := rl.Vector2{X: targetBody.X - origin.X, Y: targetBody.Y - origin.Y}.Normalize()
		if direction.X == 0 && direction.Y == 0 {
			direction.X = 1
		}
		attacks = append(attacks, Attack{Weapon: slot.ID, Origin: origin, Direction: direction, Target: target.ID, Damage: effective.Damage, Range: effective.Range, Speed: effective.Speed, Pierce: effective.Pierce})
		slot.Remaining = max(float32(0.04)*positive(l.Modifiers.AttackSpeed), base.Cooldown)
	}
	return attacks
}
