package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"otter-survival/assets"
	"otter-survival/entity"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func fixtureMap(t *testing.T, gid int) string {
	t.Helper()
	data := make([]int, 20*20)
	for i := range data {
		data[i] = gid
	}
	fixture := map[string]any{
		"width": 20, "height": 20, "tilewidth": 16, "tileheight": 16, "orientation": "orthogonal", "infinite": false,
		"layers": []any{
			map[string]any{"name": "Ground", "type": "tilelayer", "data": data, "visible": true},
			map[string]any{"name": "Collision", "type": "objectgroup", "objects": []any{
				map[string]any{"id": 1, "x": 80, "y": 0, "width": 8, "height": 320},
			}},
		},
	}
	encoded, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "map.tmj")
	if err := os.WriteFile(path, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIEnemyArchetypes(t *testing.T) {
	path := fixtureMap(t, 1)
	for _, definition := range entity.EnemyDefinitions() {
		var result simulationResult
		data := callCLI(t, 0, "simulate", "--map", path, "--actor", "enemy", "--enemy-type", definition.Name,
			"--x", "10", "--y", "40", "--target-x", "140", "--target-y", "40", "--steps", "60", "--json")
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		if !result.Passed || result.EnemyType != definition.Name || result.EnemyID != 1 || result.EnemyStats == nil || *result.EnemyStats != definition.Stats ||
			math.Abs(float64(result.Position.X-10-definition.Stats.Speed)) > 0.001 || result.SourceFrame.Y != float32(definition.SpriteRow*24) {
			t.Fatalf("CLI did not simulate the selected archetype: %s", data)
		}
	}
}

func callCLI(t *testing.T, wantCode int, args ...string) []byte {
	t.Helper()
	var out, stderr bytes.Buffer
	if code := runCLI(args, &out, &stderr); code != wantCode {
		t.Fatalf("%v: exit %d, want %d; stdout=%s stderr=%s", args, code, wantCode, out.String(), stderr.String())
	}
	return out.Bytes()
}

func TestHeadlessVerificationDeterministic(t *testing.T) {
	args := []string{"verify-world", "--seed", "166", "--steps", "40", "--json"}
	first := callCLI(t, 0, args...)
	second := callCLI(t, 0, args...)
	if !bytes.Equal(first, second) {
		t.Fatal("same seed and step count must reproduce the report")
	}
	var report verificationReport
	if err := json.Unmarshal(first, &report); err != nil {
		t.Fatal(err)
	}
	if !report.Passed || len(report.Checks) != 8 || report.VisualReview == "" {
		t.Fatalf("incomplete report: %+v", report)
	}
	if rl.IsWindowReady() || rl.IsAudioDeviceReady() || assets.GTextures != nil {
		t.Fatal("headless commands must not initialize a window, audio or GPU assets")
	}
}

func TestSimulateUsesGameMovement(t *testing.T) {
	path := fixtureMap(t, 1)
	for _, actor := range []string{"player", "enemy"} {
		args := []string{"simulate", "--map", path, "--actor", actor, "--x", "10", "--y", "40", "--steps", "240", "--json"}
		if actor == "enemy" {
			args = append(args, "--target-x", "140", "--target-y", "40")
		}
		var result simulationResult
		if err := json.Unmarshal(callCLI(t, 0, args...), &result); err != nil {
			t.Fatal(err)
		}
		if !result.Passed || (actor == "player" && result.Position != (point{X: 62, Y: 40})) || (actor == "enemy" && result.Position.X > 62.001) {
			t.Fatalf("%s must stop with foot box at the authored wall: %+v", actor, result)
		}
	}
	var slide simulationResult
	if err := json.Unmarshal(callCLI(t, 0, "simulate", "--map", path, "--x", "62", "--y", "40", "--move-x", "1", "--move-y", "1", "--steps", "60", "--json"), &slide); err != nil {
		t.Fatal(err)
	}
	if slide.Position.X != 62 || math.Abs(float64(slide.Position.Y-40)-30/math.Sqrt2) > 0.001 {
		t.Fatalf("diagonal motion must normalize and slide along the wall: %+v", slide)
	}
	blocked := callCLI(t, 1, "simulate", "--map", path, "--x", "70", "--y", "40", "--json")
	var failure simulationResult
	if err := json.Unmarshal(blocked, &failure); err != nil || failure.Passed || failure.Error == "" {
		t.Fatalf("blocked start must produce a JSON error: %s", blocked)
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"unknown"}, {"verify-world", "--steps", "0"}, {"verify-world", "--bad-flag"}, {"verify-world", "extra"},
		{"simulate", "--actor", "boss"}, {"simulate", "--dt", "NaN"}, {"simulate", "--dt", "Inf"},
		{"simulate", "--dt", "0"}, {"simulate", "--dt", "1e-100"}, {"simulate", "--steps", "-1"},
		{"simulate", "--x", "10"}, {"simulate", "--target-y", "10"}, {"simulate", "--move-x", "1e30"},
		{"simulate", "--actor", "enemy", "--enemy-type", "boss"}, {"simulate", "--enemy-type", "wolf"},
	} {
		callCLI(t, 2, args...)
	}
	callCLI(t, 0, "help")
	callCLI(t, 0, "verify-world", "--help")
	callCLI(t, 0, "simulate", "--help")
	callCLI(t, 0, "simulate", "--weapon", "all", "--steps", "120", "--json")
	callCLI(t, 2, "simulate", "--weapon", "unknown")
	callCLI(t, 0, "verify-world", "--map", fixtureMap(t, 1), "--steps", "10", "--json")
	var report verificationReport
	if err := json.Unmarshal(callCLI(t, 1, "verify-world", "--map", "missing-map.tmj", "--json"), &report); err != nil || report.Passed {
		t.Fatal("missing map must produce a failed JSON report")
	}
	var badAtlas verificationReport
	if err := json.Unmarshal(callCLI(t, 1, "verify-world", "--map", fixtureMap(t, 999), "--steps", "1", "--json"), &badAtlas); err != nil {
		t.Fatal(err)
	}
	foundFailure := false
	for _, check := range badAtlas.Checks {
		if check.Name == "atlas_sampling" && !check.Passed {
			foundFailure = true
		}
	}
	if !foundFailure {
		t.Fatal("out-of-atlas tile references must fail verification")
	}
}
