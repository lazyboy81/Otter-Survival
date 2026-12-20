package weapons

import (
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestTargetingAndIndependentTimers(t *testing.T) {
	player := entity.NewPlayer(100, 100, entity.Otter)
	a, _ := entity.NewEnemy(120, 100, entity.Larvae, player)
	a.ID = 2
	b, _ := entity.NewEnemy(110, 100, entity.Fly, player)
	b.ID = 1
	far, _ := entity.NewEnemy(500, 100, entity.Wolf, player)
	far.ID = 3
	loadout := NewLoadout()
	loadout.Equip(combat.RiverPulse)
	if len(loadout.Update(0, player, nil)) != 0 {
		t.Fatal("no target must not create attacks")
	}
	attacks := loadout.Update(0, player, []*entity.Enemy{a, far, b})
	if len(attacks) != 2 || attacks[0].Target != b.ID {
		t.Fatal("nearest in-range target not selected")
	}
	b.MarkDead()
	loadout.Modifiers.AttackSpeed = 2
	attacks = loadout.Update(0.4, player, []*entity.Enemy{b, a})
	if len(attacks) != 1 || attacks[0].Weapon != combat.PebbleLauncher || attacks[0].Target != a.ID {
		t.Fatal("speed change or independent timers failed")
	}
	loadout.Modifiers.Damage = 2
	attacks = loadout.Update(0.4, player, []*entity.Enemy{a})
	if len(attacks) != 1 || attacks[0].Damage != 16 {
		t.Fatal("effective damage change failed")
	}
	base, _ := DefinitionFor(combat.PebbleLauncher)
	for _, speed := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), 1e30} {
		effective := Effective(base, Modifiers{AttackSpeed: speed})
		if effective.Cooldown < 0.04 || math.IsNaN(float64(effective.Cooldown)) {
			t.Fatal("invalid effective cooldown")
		}
	}
	player.Health.Kill()
	if len(loadout.Update(10, player, []*entity.Enemy{a})) != 0 {
		t.Fatal("dead player must not attack")
	}
}
