package main

import (
	"encoding/json"
	"flag"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"io"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"otter-survival/weapons"
	"sort"
	"time"
)

type hordeReport struct {
	Passed          bool    `json:"passed"`
	Steps           int     `json:"steps"`
	Peak            int     `json:"peak_enemies"`
	CoincidentPairs int     `json:"coincident_pairs"`
	Moved           int     `json:"moved_enemies"`
	MedianMS        float64 `json:"median_cpu_ms"`
	P95MS           float64 `json:"p95_cpu_ms"`
	MaxMS           float64 `json:"max_cpu_ms"`
	Error           string  `json:"error,omitempty"`
}

func hordeCommand(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("verify-horde", flag.ContinueOnError)
	fs.SetOutput(errOut)
	steps := fs.Int("steps", 600, "simulation steps (1..3600); timing excludes initial placement")
	jsonOutput := fs.Bool("json", false, "emit machine-readable CPU timings")
	if code := parseFlags(fs, args, errOut); code >= 0 {
		return code
	}
	if *steps < 1 || *steps > 3600 {
		fmt.Fprintln(errOut, "steps must be 1..3600")
		return 2
	}
	report := verifyHorde(*steps)
	if *jsonOutput {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	} else {
		fmt.Fprintf(out, "Horde passed=%t; peak=%d; moved=%d; coincident pairs=%d; CPU median=%.3fms p95=%.3fms max=%.3fms\n", report.Passed, report.Peak, report.Moved, report.CoincidentPairs, report.MedianMS, report.P95MS, report.MaxMS)
		if report.Error != "" {
			fmt.Fprintln(out, report.Error)
		}
	}
	if !report.Passed {
		return 1
	}
	return 0
}

func verifyHorde(steps int) hordeReport {
	report := hordeReport{Passed: true, Steps: steps}
	fail := func(err error) hordeReport { report.Passed = false; report.Error = err.Error(); return report }
	world, err := map_maker.ReadMap(map_maker.DefaultMapPath)
	if err != nil {
		return fail(err)
	}
	r := newRun(world)
	if r == nil {
		return fail(fmt.Errorf("no player spawn"))
	}
	r.player.Health = combat.NewHealth(1e9)
	r.weapons = weapons.EmptyLoadout()
	r.elapsed = 360
	starts := make(map[entity.EnemyID]rl.Vector2)
	// Non-overlapping grid placements cover the map rather than a synthetic arena.
	for y := float32(0); y+24 <= float32(world.MapHeight()) && r.enemies.Len() < 160; y += 32 {
		for x := float32(0); x+24 <= float32(world.MapWidth()) && r.enemies.Len() < 160; x += 32 {
			e, err := r.enemies.Spawn(entity.EnemyType(r.enemies.Len()%4), rl.Vector2{X: x, Y: y}, world.Collision)
			if err == nil {
				starts[e.ID] = e.Position
			}
		}
	}
	if r.enemies.Len() != 160 {
		return fail(fmt.Errorf("could only place %d enemies", r.enemies.Len()))
	}
	times := make([]float64, 0, steps)
	for i := 0; i < steps; i++ {
		direction := []rl.Vector2{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}[(i/120)%4]
		start := time.Now()
		r.Step(1.0/60, direction, world)
		times = append(times, float64(time.Since(start))/float64(time.Millisecond))
		report.Peak = max(report.Peak, r.enemies.Len())
		if r.enemies.Len() > 160 {
			return fail(fmt.Errorf("spawn cap exceeded at step %d", i))
		}
		for _, e := range r.enemies.Enemies() {
			if !world.Collision.CanPlace(e.SpriteBounds(), e.Collider) {
				return fail(fmt.Errorf("enemy %d entered solid at step %d", e.ID, i))
			}
		}
	}
	for i, e := range r.enemies.Enemies() {
		if e.Position.Distance(starts[e.ID]) > 1 {
			report.Moved++
		}
		for _, other := range r.enemies.Enemies()[i+1:] {
			if e.Position.Distance(other.Position) < 0.1 {
				report.CoincidentPairs++
			}
		}
	}
	sort.Float64s(times)
	report.MedianMS = times[len(times)/2]
	report.P95MS = times[(len(times)-1)*95/100]
	report.MaxMS = times[len(times)-1]
	if report.Moved == 0 || report.CoincidentPairs > 0 {
		return fail(fmt.Errorf("horde is stationary or contains exact stacks"))
	}
	return report
}
