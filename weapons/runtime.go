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

func baseDefinitionFor(id combat.WeaponID) (Definition, bool) {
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

func DefinitionFor(id combat.WeaponID) (Definition, bool) { return DefinitionAt(id, 1) }
func DefinitionAt(id combat.WeaponID, level int) (Definition, bool) {
	base, ok := baseDefinitionFor(id)
	if !ok || level < 1 || level > 5 {
		return Definition{}, false
	}
	i := level - 1
	switch id {
	case combat.PebbleLauncher:
		base.Damage = [5]float32{8, 10, 12, 15, 18}[i]
		base.Cooldown = [5]float32{0.8, 0.75, 0.7, 0.65, 0.6}[i]
		base.Count = [5]int{1, 1, 2, 2, 3}[i]
		base.Pierce = [5]int{0, 1, 1, 2, 3}[i]
		base.Speed = [5]float32{180, 190, 200, 210, 220}[i]
		base.Range = [5]float32{160, 170, 180, 190, 200}[i]
	case combat.OrbitingShells:
		base.Damage = [5]float32{6, 7, 8, 10, 12}[i]
		base.Count = [5]int{2, 2, 3, 3, 4}[i]
		base.OrbitSpeed = [5]float32{2, 2.2, 2.4, 2.7, 3}[i]
		base.Range = [5]float32{32, 34, 36, 38, 40}[i]
		base.Cooldown = [5]float32{0.4, 0.4, 0.35, 0.35, 0.3}[i]
	case combat.RiverPulse:
		base.Damage = [5]float32{12, 16, 20, 25, 32}[i]
		base.Range = [5]float32{64, 72, 80, 88, 96}[i]
		base.Cooldown = [5]float32{3, 2.8, 2.6, 2.4, 2.2}[i]
	}
	return base, true
}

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

func (l *Loadout) Upgrade(id combat.WeaponID) bool {
	slot := l.Runtime(id)
	if slot == nil {
		return l.Equip(id)
	}
	definition, ok := DefinitionAt(id, slot.Level+1)
	if !ok {
		return false
	}
	if slot.Config.Cooldown > 0 {
		slot.Remaining *= definition.Cooldown / slot.Config.Cooldown
	}
	slot.Level++
	slot.Config = definition
	return true
}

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
		count := 1
		if slot.ID == combat.PebbleLauncher {
			count = max(1, effective.Count)
		}
		for i := 0; i < count; i++ {
			angle := (float64(i) - float64(count-1)/2) * 0.12
			sin, cos := math.Sincos(angle)
			aim := rl.Vector2{X: direction.X*float32(cos) - direction.Y*float32(sin), Y: direction.X*float32(sin) + direction.Y*float32(cos)}
			attacks = append(attacks, Attack{Weapon: slot.ID, Origin: origin, Direction: aim, Target: target.ID, Damage: effective.Damage, Range: effective.Range, Speed: effective.Speed, Pierce: effective.Pierce})
		}
		slot.Remaining = max(float32(0.04)*positive(l.Modifiers.AttackSpeed), base.Cooldown)
	}
	return attacks
}
