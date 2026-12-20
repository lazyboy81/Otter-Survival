package spawning

import (
	"otter-survival/collision"
	"otter-survival/entity"
	"testing"
)

func TestPhaseBoundariesAndWeights(t *testing.T) {
	director, err := NewDirector(DefaultPhases(), 171)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		time float32
		name string
	}{{0, "Shallows"}, {119.99, "Shallows"}, {120, "Gathering"}, {240, "Hunt"}, {360, "Flood"}, {479.99, "Flood"}, {480, "Boss encounter"}} {
		phase := director.PhaseAt(tc.time)
		if phase.Name != tc.name {
			t.Fatalf("phase at %g = %s", tc.time, phase.Name)
		}
		for range 100 {
			kind := director.choose(phase)
			eligible := false
			for _, weight := range phase.Weights {
				if weight.Kind == kind && weight.Value > 0 {
					eligible = true
				}
			}
			if !eligible {
				t.Fatal("weighted choice selected an ineligible type")
			}
		}
	}
	phases := DefaultPhases()
	for i := 1; i < len(phases); i++ {
		if phases[i].Interval >= phases[i-1].Interval || phases[i].Cap <= phases[i-1].Cap {
			t.Fatal("regular phases must increase pressure")
		}
	}
	if director.BossDue(479.99) || !director.BossDue(480) {
		t.Fatal("boss boundary failed")
	}
	if _, err := NewDirector([]Phase{{Start: 0, Interval: 1, Cap: 10}}, 1); err == nil {
		t.Fatal("empty weighted phase accepted")
	}
}

func TestDirectorReplayAndInactiveTime(t *testing.T) {
	var first []entity.EnemyType
	for replay := 0; replay < 2; replay++ {
		director, _ := NewDirector(DefaultPhases(), 171)
		manager := entity.NewEnemyManager(entity.NewPlayer(400, 300, entity.Otter))
		world := collision.World{Bounds: collision.Rect{Width: 1024, Height: 768}}
		view := collision.Rect{X: 300, Y: 200, Width: 256, Height: 192}
		for range 100 {
			director.Update(0, 360, view, world, manager)
		}
		if manager.Len() != 0 {
			t.Fatal("inactive simulation must not accrue spawns")
		}
		for i := 0; i < 80; i++ {
			director.Update(0.5, 360+float32(i)*0.5, view, world, manager)
		}
		for i, enemy := range manager.Enemies() {
			if replay == 0 {
				first = append(first, enemy.Kind)
			} else if i >= len(first) || first[i] != enemy.Kind {
				t.Fatal("seeded phase replay changed")
			}
		}
		if replay == 1 && len(first) != manager.Len() {
			t.Fatal("replay count changed")
		}
	}
}
