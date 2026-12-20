package weapons

import (
	"otter-survival/combat"
	"otter-survival/entity"
	"testing"
)

func TestWeaponAcquisitionAndFiveLevels(t *testing.T) {
	loadout := NewLoadout()
	if len(loadout.Slots()) != 1 || loadout.Runtime(combat.OrbitingShells) != nil {
		t.Fatal("normal run must start with only Pebble")
	}
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		if loadout.Runtime(id) == nil {
			if !loadout.Upgrade(id) || loadout.Runtime(id).Level != 1 {
				t.Fatal("acquisition failed")
			}
		}
		for level := 2; level <= 5; level++ {
			if !loadout.Upgrade(id) || loadout.Runtime(id).Level != level {
				t.Fatal("upgrade did not advance exactly one level")
			}
			want, _ := DefinitionAt(id, level)
			if loadout.Runtime(id).Config != want {
				t.Fatal("predefined config not applied")
			}
		}
		if loadout.Upgrade(id) || loadout.Runtime(id).Level != 5 {
			t.Fatal("max level not enforced")
		}
	}
	player := entity.NewPlayer(100, 100, entity.Otter)
	enemy, _ := entity.NewEnemy(120, 100, entity.Wolf, player)
	enemy.ID = 1
	attacks := loadout.Update(0, player, []*entity.Enemy{enemy})
	pebbles := 0
	for _, attack := range attacks {
		if attack.Weapon == combat.PebbleLauncher {
			pebbles++
			if attack.Pierce != 3 {
				t.Fatal("piercing upgrade missing")
			}
		}
	}
	if pebbles != 3 {
		t.Fatal("projectile count upgrade missing")
	}
}
