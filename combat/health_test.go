package combat

import (
	"math"
	"testing"
)

func TestHealthPipeline(t *testing.T) {
	h := NewHealth(20)
	source := Source{Weapon: PebbleLauncher}
	hit := h.Damage(Attack{Base: 4, Multiplier: 1.5, Source: source})
	if hit.Amount != 6 || hit.Killed || h.Current() != 14 || h.LastSource() != source {
		t.Fatal("damage must apply modifiers and preserve its source")
	}
	if h.Heal(100) != 6 || h.Current() != 20 || h.Heal(1) != 0 {
		t.Fatal("healing must clamp to maximum")
	}
	hit = h.Damage(Attack{Base: math.MaxFloat32, Multiplier: math.MaxFloat32, Source: Source{Weapon: RiverPulse}})
	if hit.Amount != 20 || !hit.Killed || h.Current() != 0 {
		t.Fatal("overkill must clamp and report one death")
	}
	if h.Damage(Attack{Base: 1, Multiplier: 1}).Killed || h.Heal(100) != 0 || h.Kill() || h.LastSource().Weapon != RiverPulse {
		t.Fatal("dead health must reject damage, healing and repeated death")
	}
}

func TestInvalidHealthInputs(t *testing.T) {
	for _, value := range []float32{-1, 0, float32(math.NaN()), float32(math.Inf(1))} {
		if NewHealth(value).Alive() {
			t.Fatal("invalid maximum must not create living health")
		}
		h := NewHealth(10)
		h.Damage(Attack{Base: value, Multiplier: 1})
		h.Damage(Attack{Base: 1, Multiplier: value})
		if h.Heal(value) != 0 || h.Current() != 10 {
			t.Fatal("invalid amounts must not corrupt health")
		}
	}
}

func TestCombatCircles(t *testing.T) {
	base := Circle{Radius: 6}
	for _, tc := range []struct {
		circle Circle
		want   bool
	}{
		{Circle{X: 12, Radius: 6}, true}, {Circle{X: 12.01, Radius: 6}, false},
		{Circle{X: 8, Y: 8, Radius: 6}, true}, {Circle{X: 9, Y: 9, Radius: 6}, false},
		{Circle{}, false}, {Circle{Radius: -1}, false}, {Circle{X: float32(math.NaN()), Radius: 6}, false},
	} {
		if base.Overlaps(tc.circle) != tc.want || tc.circle.Overlaps(base) != tc.want {
			t.Fatalf("unexpected circle contact: %+v", tc)
		}
	}
}
