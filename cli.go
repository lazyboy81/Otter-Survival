package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"otter-survival/weapons"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const cliHelp = `Usage: otter-survival [command] [flags]

With no arguments, the normal game opens. These commands never create a window or audio device:
  verify-world   Audit the map, sprites, movement, camera and tile access
  simulate       Advance player movement or enemy pursuit with fixed input
  verify-horde   Measure a bounded 160-enemy simulation on the authored map
  verify-game    Check a full eight-minute run, boss victory, defeat and reset
  help           Show this help

Use <command> --help for flags. Run from the repository root so assets resolve.
Exit codes: 0 = success, 1 = failed check, 2 = invalid command or arguments.
`

func runCLI(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errOut, cliHelp)
		return 2
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Fprint(out, cliHelp)
		return 0
	case "verify-world":
		return verifyCommand(args[1:], out, errOut)
	case "simulate":
		return simulateCommand(args[1:], out, errOut)
	case "verify-horde":
		return hordeCommand(args[1:], out, errOut)
	case "verify-game":
		return gameVerificationCommand(args[1:], out, errOut)
	default:
		fmt.Fprintf(errOut, "unknown command %q\n%s", args[0], cliHelp)
		return 2
	}
}

func parseFlags(fs *flag.FlagSet, args []string, errOut io.Writer) int {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(errOut, "unexpected positional arguments:", fs.Args())
		return 2
	}
	return -1
}

func verifyCommand(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("verify-world", flag.ContinueOnError)
	fs.SetOutput(errOut)
	path := fs.String("map", map_maker.DefaultMapPath, "Tiled JSON map path")
	steps := fs.Int("steps", 1000, "fixed steps per traversal case (1..100000)")
	seed := fs.Int64("seed", 166, "deterministic movement seed")
	jsonOutput := fs.Bool("json", false, "emit a machine-readable report")
	if code := parseFlags(fs, args, errOut); code >= 0 {
		return code
	}
	if *steps < 1 || *steps > 100000 {
		fmt.Fprintln(errOut, "steps must be between 1 and 100000")
		return 2
	}
	report := verifyWorld(*path, *seed, *steps)
	if *jsonOutput {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	} else {
		for _, check := range report.Checks {
			label := "PASS"
			if !check.Passed {
				label = "FAIL"
			}
			fmt.Fprintf(out, "%s %-18s %s\n", label, check.Name, check.Detail)
		}
		fmt.Fprintf(out, "Seed: %d; steps per case: %d. %s\n", report.Seed, report.Steps, report.VisualReview)
	}
	if !report.Passed {
		return 1
	}
	return 0
}

type point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type simulationResult struct {
	Passed         bool                        `json:"passed"`
	Actor          string                      `json:"actor"`
	Steps          int                         `json:"steps"`
	StepsRun       int                         `json:"steps_run"`
	Health         float32                     `json:"health"`
	Dead           bool                        `json:"dead"`
	Victory        bool                        `json:"victory"`
	Statistics     RunStatistics               `json:"statistics"`
	Kills          int                         `json:"kills"`
	XP             float64                     `json:"xp"`
	Pickups        int                         `json:"pickups"`
	Enemies        int                         `json:"enemies"`
	Elapsed        float32                     `json:"elapsed"`
	DamageByWeapon map[combat.WeaponID]float32 `json:"damage_by_weapon,omitempty"`
	DT             float32                     `json:"dt"`
	Start          point                       `json:"start"`
	Position       point                       `json:"position"`
	SourceFrame    rl.Rectangle                `json:"source_frame"`
	EnemyType      string                      `json:"enemy_type,omitempty"`
	EnemyID        entity.EnemyID              `json:"enemy_id,omitempty"`
	EnemyStats     *entity.EnemyStats          `json:"enemy_stats,omitempty"`
	Error          string                      `json:"error,omitempty"`
}

func simulateCommand(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("simulate", flag.ContinueOnError)
	fs.SetOutput(errOut)
	path := fs.String("map", map_maker.DefaultMapPath, "Tiled JSON map path")
	actor := fs.String("actor", "player", "player or enemy")
	enemyName := fs.String("enemy-type", "larvae", "larvae, fly, thingy or wolf (enemy actor only)")
	weaponNames := fs.String("weapon", "pebble_launcher", "player weapons: comma-separated IDs or all")
	x := fs.Float64("x", 0, "sprite starting X; supply together with --y (default: valid player spawn)")
	y := fs.Float64("y", 0, "sprite starting Y")
	mx := fs.Float64("move-x", 1, "player movement direction X (normalized with Y)")
	my := fs.Float64("move-y", 0, "player movement direction Y")
	tx := fs.Float64("target-x", 0, "enemy target X; supply together with --target-y (default: player spawn)")
	ty := fs.Float64("target-y", 0, "enemy target Y")
	steps := fs.Int("steps", 60, "fixed simulation steps (1..100000)")
	dt := fs.Float64("dt", 1.0/60, "seconds per step (greater than 0, at most 1)")
	jsonOutput := fs.Bool("json", false, "emit a machine-readable result")
	if code := parseFlags(fs, args, errOut); code >= 0 {
		return code
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	kind, validKind := entity.ParseEnemyType(*enemyName)
	selectedWeapons, weaponErr := parseWeapons(*weaponNames)
	if weaponErr != nil || (*actor != "player" && set["weapon"]) {
		fmt.Fprintln(errOut, "weapon requires actor player and valid unique weapon IDs (or all)")
		return 2
	}
	if !validKind || (*actor != "enemy" && set["enemy-type"]) {
		fmt.Fprintln(errOut, "enemy-type requires --actor enemy and must be larvae, fly, thingy or wolf")
		return 2
	}
	if (*actor != "player" && *actor != "enemy") || *steps < 1 || *steps > 100000 || float32(*dt) <= 0 || *dt > 1 ||
		set["x"] != set["y"] || set["target-x"] != set["target-y"] {
		fmt.Fprintln(errOut, "use actor player|enemy, 1..100000 steps, 0 < dt <= 1, and complete coordinate pairs")
		return 2
	}
	for _, value := range []float64{*x, *y, *mx, *my, *tx, *ty, *dt} {
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > 1e6 {
			fmt.Fprintln(errOut, "numeric values must be finite and at most 1000000 in magnitude")
			return 2
		}
	}
	var start, target *point
	if set["x"] {
		start = &point{float32(*x), float32(*y)}
	}
	if set["target-x"] {
		target = &point{float32(*tx), float32(*ty)}
	}
	result, err := simulate(simulationResult{Actor: *actor, Steps: *steps, DT: float32(*dt)}, *path, start, target, rl.Vector2{X: float32(*mx), Y: float32(*my)}, kind, selectedWeapons)
	result.Passed = err == nil
	if err != nil {
		result.Error = err.Error()
	}
	if *jsonOutput {
		if err := json.NewEncoder(out).Encode(result); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	} else if err != nil {
		fmt.Fprintln(out, "FAIL", err)
	} else {
		fmt.Fprintf(out, "PASS %s: (%g, %g) -> (%g, %g), %d steps at dt=%g\n", result.Actor, result.Start.X, result.Start.Y, result.Position.X, result.Position.Y, result.Steps, result.DT)
	}
	if err != nil {
		return 1
	}
	return 0
}

func simulate(result simulationResult, path string, start, targetPosition *point, direction rl.Vector2, kind entity.EnemyType, selectedWeapons []combat.WeaponID) (simulationResult, error) {
	world, err := map_maker.ReadMap(path)
	if err != nil {
		return result, err
	}
	run := newRun(world)
	if run == nil {
		return result, fmt.Errorf("map has no valid player spawn")
	}
	player := run.player
	if result.Actor == "player" {
		run.weapons = weapons.EmptyLoadout()
		for _, id := range selectedWeapons {
			run.weapons.Equip(id)
		}
	}
	defaultTarget := player.Position
	if start != nil {
		player.Position = rl.Vector2{X: start.X, Y: start.Y}
	}
	if !world.Collision.CanPlace(player.SpriteBounds(), player.Collider) {
		return result, fmt.Errorf("requested start is outside the map or inside a solid")
	}
	result.Start = point{player.Position.X, player.Position.Y}
	current := &player.Entity
	var enemy *entity.Enemy
	if result.Actor == "enemy" {
		target := entity.NewPlayer(defaultTarget.X, defaultTarget.Y, entity.Otter)
		if targetPosition != nil {
			target.Position = rl.Vector2{X: targetPosition.X, Y: targetPosition.Y}
		}
		if !world.Collision.CanPlace(target.SpriteBounds(), target.Collider) {
			return result, fmt.Errorf("enemy target is outside the map or inside a solid")
		}
		run.enemies = entity.NewEnemyManager(target)
		enemy, err = run.enemies.Spawn(kind, player.Position, world.Collision)
		if err != nil {
			return result, err
		}
		stats := enemy.Stats
		result.EnemyType, result.EnemyID, result.EnemyStats = kind.String(), enemy.ID, &stats
		current = &enemy.Entity
	}
	for i := 0; i < result.Steps; i++ {
		for enemy == nil && run.progress.Pending > 0 {
			run.ensureChoices()
			if !run.chooseUpgrade(0, run.choiceVersion) {
				return result, fmt.Errorf("automatic upgrade selection failed")
			}
		}
		if enemy == nil && (!player.Health.Alive() || run.won) {
			break
		}
		if enemy == nil {
			run.Step(result.DT, direction, world)
			result.SourceFrame = player.SourceFrame()
		} else {
			run.enemies.Update(result.DT, world.Collision)
			run.enemies.RemoveDead()
			result.SourceFrame = enemy.SourceFrame()
		}
		result.Position = point{current.Position.X, current.Position.Y}
		result.StepsRun = i + 1
		if !world.Collision.CanPlace(current.SpriteBounds(), current.Collider) {
			return result, fmt.Errorf("invalid %s placement at step %d", result.Actor, i)
		}
	}
	result.Health, result.Dead = player.Health.Current(), !player.Health.Alive()
	result.Victory, result.Statistics = run.won, run.snapshot()
	result.Kills, result.Enemies, result.Elapsed, result.DamageByWeapon = run.kills, run.enemies.Len(), run.elapsed, run.damageByWeapon
	result.XP, result.Pickups = run.xp, len(run.pickups.Items())
	if enemy != nil {
		result.Health, result.Dead = enemy.Health.Current(), !enemy.Alive()
	}
	return result, nil
}

func parseWeapons(value string) ([]combat.WeaponID, error) {
	if value == "all" {
		return []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse}, nil
	}
	var ids []combat.WeaponID
	seen := make(map[combat.WeaponID]bool)
	for _, name := range strings.Split(value, ",") {
		id := combat.WeaponID(strings.TrimSpace(name))
		if _, ok := weapons.DefinitionFor(id); !ok || seen[id] {
			return nil, fmt.Errorf("invalid or duplicate weapon %q", name)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}
