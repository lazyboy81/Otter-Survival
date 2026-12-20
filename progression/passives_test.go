package progression

import "testing"

func TestAllPassiveCategoriesAndCaps(t *testing.T) {
	var ranks Passives
	base := ranks.Stats()
	for _, definition := range PassiveDefinitions() {
		for i := 0; i < 5; i++ {
			if !ranks.Add(definition.Kind) {
				t.Fatal("rank rejected early")
			}
		}
		if ranks.Add(definition.Kind) || ranks.Rank(definition.Kind) != 5 {
			t.Fatal("rank cap failed")
		}
	}
	stats := ranks.Stats()
	if stats.Damage <= base.Damage || stats.AttackSpeed <= base.AttackSpeed || stats.MoveSpeed <= base.MoveSpeed || stats.MaxHP != 150 || stats.MagnetRadius <= base.MagnetRadius || stats.ProjectileSpeed <= base.ProjectileSpeed || stats.Area <= base.Area || stats.XP != 1.5 {
		t.Fatal("a passive category has no effect")
	}
	if ranks.Stats() != stats || ranks.Add(Passive(255)) {
		t.Fatal("recompute or invalid rank handling failed")
	}
}
