package main

import "testing"

func TestHordeDensityAndCap(t *testing.T) {
	report := verifyHorde(120)
	if !report.Passed || report.Peak != 160 || report.Moved < 120 {
		t.Fatalf("horde regression: %+v", report)
	}
	// Timings are observations, never assertions tied to the test host's speed.
}
