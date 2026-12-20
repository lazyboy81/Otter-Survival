package progression

type Passive uint8

const (
	Might Passive = iota
	QuickReflexes
	SwiftPaws
	Vitality
	Magnetism
	Precision
	Amplification
	Wisdom
)

type PassiveDefinition struct {
	Kind              Passive
	Name, Description string
	MaxRank           int
}

func PassiveDefinitions() [8]PassiveDefinition {
	return [8]PassiveDefinition{
		{Might, "Might", "+10% damage", 5}, {QuickReflexes, "Quick Reflexes", "+8% attack speed", 5},
		{SwiftPaws, "Swift Paws", "+5% movement speed", 5}, {Vitality, "Vitality", "+10 max HP and current HP", 5},
		{Magnetism, "Magnetism", "+25% pickup attraction radius", 5}, {Precision, "Precision", "+10% projectile speed", 5},
		{Amplification, "Amplification", "+10% weapon area/range", 5}, {Wisdom, "Wisdom", "+10% XP", 5},
	}
}

type Passives struct{ ranks [8]int }

func (p Passives) Rank(kind Passive) int {
	if int(kind) >= len(p.ranks) {
		return 0
	}
	return p.ranks[kind]
}
func (p *Passives) Add(kind Passive) bool {
	if int(kind) >= len(p.ranks) || p.ranks[kind] >= 5 {
		return false
	}
	p.ranks[kind]++
	return true
}

type Stats struct {
	Damage, AttackSpeed, MoveSpeed, MaxHP, MagnetRadius, ProjectileSpeed, Area float32
	XP                                                                         float64
}

// Recompute from base values; repeatedly applying the same ranks never compounds.
func (p Passives) Stats() Stats {
	return Stats{
		Damage: 1 + 0.1*float32(p.Rank(Might)), AttackSpeed: 1 + 0.08*float32(p.Rank(QuickReflexes)),
		MoveSpeed: 30 * (1 + 0.05*float32(p.Rank(SwiftPaws))), MaxHP: 100 + 10*float32(p.Rank(Vitality)),
		MagnetRadius: 32 * (1 + 0.25*float32(p.Rank(Magnetism))), ProjectileSpeed: 1 + 0.1*float32(p.Rank(Precision)),
		Area: 1 + 0.1*float32(p.Rank(Amplification)), XP: 1 + 0.1*float64(p.Rank(Wisdom)),
	}
}
