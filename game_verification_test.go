package main

import (
	"encoding/json"
	"testing"
)

func TestCompleteGameIntegration(t *testing.T) {
	data := callCLI(t, 0, "verify-game", "--json")
	var report gameVerificationReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if !report.Passed || len(report.Checks) != 4 || report.Victory.Duration < 480 || report.Defeat.DamageTaken != 100 {
		t.Fatalf("incomplete integration: %s", data)
	}
	callCLI(t, 2, "verify-game", "extra")
	callCLI(t, 0, "verify-game", "--help")
}
