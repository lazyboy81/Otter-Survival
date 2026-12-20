package progression

import "testing"

func TestLinearCurveOverflowAndQueuedChoices(t *testing.T) {
	curve := NewCurve(5, 3)
	if curve.Add(4) != 0 || curve.XP != 4 || curve.Level != 1 {
		t.Fatal("premature level")
	}
	if curve.Add(1) != 1 || curve.Level != 2 || curve.Pending != 1 || curve.XP != 0 || curve.Threshold() != 8 {
		t.Fatal("single level failed")
	}
	if !curve.Resolve() || curve.Resolve() {
		t.Fatal("choice must consume one queued level")
	}
	if curve.Add(20) != 2 || curve.Level != 4 || curve.Pending != 2 || curve.XP != 1 || curve.Total != 25 {
		t.Fatal("multi-level carry/queue failed")
	}
	curve = NewCurve(11, 3)
	for range 10 {
		curve.Add(1.1)
	}
	if curve.Level != 2 || curve.Pending != 1 || curve.XP > 1e-8 {
		t.Fatal("fractional XP must not be lost at the boundary")
	}
}
