// Package combat holds gameplay rules without input or drawing.
package combat

import "math"

type WeaponID string

const (
	PebbleLauncher WeaponID = "pebble_launcher"
	OrbitingShells WeaponID = "orbiting_shells"
	RiverPulse     WeaponID = "river_pulse"
)

type Source struct {
	Weapon  WeaponID `json:"weapon,omitempty"`
	EnemyID uint64   `json:"enemy_id,omitempty"`
}

type Attack struct {
	Base, Multiplier float32
	Source           Source
}

type Hit struct {
	Amount float32
	Killed bool
	Source Source
}

type Health struct {
	current, maximum float32
	lastSource       Source
}

func finite(value float32) bool { return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0) }

func NewHealth(maximum float32) Health {
	if !finite(maximum) || maximum <= 0 {
		return Health{}
	}
	return Health{current: maximum, maximum: maximum}
}

func (h Health) Current() float32   { return h.current }
func (h Health) Max() float32       { return h.maximum }
func (h Health) Alive() bool        { return h.current > 0 }
func (h Health) LastSource() Source { return h.lastSource }

func (h *Health) Damage(attack Attack) Hit {
	if !h.Alive() || !finite(attack.Base) || !finite(attack.Multiplier) || attack.Base <= 0 || attack.Multiplier <= 0 {
		return Hit{}
	}
	amount := float32(math.Min(float64(h.current), float64(attack.Base)*float64(attack.Multiplier)))
	h.current = max(0, h.current-amount)
	h.lastSource = attack.Source
	return Hit{Amount: amount, Killed: !h.Alive(), Source: attack.Source}
}

// Heal cannot resurrect an entity. Starting another run creates fresh health.
func (h *Health) Heal(amount float32) float32 {
	if !h.Alive() || !finite(amount) || amount <= 0 {
		return 0
	}
	applied := min(amount, h.maximum-h.current)
	h.current += applied
	return applied
}

func (h *Health) Kill() bool { return h.Damage(Attack{Base: h.current, Multiplier: 1}).Killed }
