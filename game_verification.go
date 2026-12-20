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
	"otter-survival/progression"
	"otter-survival/weapons"
)

type gameVerificationReport struct {
	Passed     bool                `json:"passed"`
	Checks     []verificationCheck `json:"checks"`
	Victory    RunStatistics       `json:"victory"`
	Defeat     RunStatistics       `json:"defeat"`
	Diagnostic string              `json:"diagnostic"`
}

func gameVerificationCommand(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("verify-game", flag.ContinueOnError)
	fs.SetOutput(errOut)
	jsonOutput := fs.Bool("json", false, "emit machine-readable integration results")
	if code := parseFlags(fs, args, errOut); code >= 0 {
		return code
	}
	report := verifyGame()
	if *jsonOutput {
		if err := json.NewEncoder(out).Encode(report); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	} else {
		for _, check := range report.Checks {
			fmt.Fprintf(out, "%t %-20s %s\n", check.Passed, check.Name, check.Detail)
		}
		fmt.Fprintln(out, report.Diagnostic)
	}
	if !report.Passed {
		return 1
	}
	return 0
}
func verifyGame() gameVerificationReport {
	report := gameVerificationReport{Passed: true, Diagnostic: "Full victory route uses normal player health, authored geometry, spawn phases, randomized XP choices and weapon damage. Scripted self-testing verifies integration; difficulty tuning and human play review remain separate."}
	add := func(name, detail string, err error) {
		if err != nil {
			report.Passed = false
			detail = err.Error()
		}
		report.Checks = append(report.Checks, verificationCheck{Name: name, Detail: detail, Passed: err == nil})
	}
	world, err := map_maker.ReadMap(map_maker.DefaultMapPath)
	if err != nil {
		add("map", "", err)
		return report
	}
	report.Victory, err = verifyFullVictory(world)
	add("full_victory", "Eight active minutes, all phases, all three weapons, XP upgrades and one defeated boss", err)
	report.Defeat, err = verifyDefeat(world)
	add("defeat", "Lethal actual contact, clamped damage accounting and frozen terminal state", err)
	add("simultaneous_death", "Boss and player die in one combat frame; defeat wins", verifySimultaneousDeath(world))
	add("queue_pause_restart", "Queued choices freeze time; pause preserves offer; stale choices fail; fresh run owns clean systems", verifyQueueRestart(world))
	return report
}

// Prefer weapon acquisition/levels, then the first eligible passive. It still
// consumes actual randomized offers and one pending choice each time.
func chooseVerificationUpgrade(g *Game) bool {
	r := g.run
	r.ensureChoices()
	index := 0
	for i, choice := range r.choices {
		if choice.kind == weaponChoice {
			index = i
			break
		}
	}
	if !r.chooseUpgrade(index, r.choiceVersion) {
		return false
	}
	if r.progress.Pending == 0 {
		return g.transition(StatePlaying)
	}
	return true
}

func verifyFullVictory(world *map_maker.WorldMap) (RunStatistics, error) {
	g := newGame(world)
	if !g.transition(StatePlaying) {
		return RunStatistics{}, fmt.Errorf("start failed")
	}
	r := g.run
	observed := map[int]bool{}
	bossStates := map[entity.BossState]bool{}
	var boss *entity.Enemy
	for step := 0; step < 14000 && g.state != StateVictory && g.state != StateDefeat; step++ {
		for g.state == StateLevelUp {
			if !chooseVerificationUpgrade(g) {
				return r.snapshot(), fmt.Errorf("upgrade failed")
			}
		}
		observed[int(r.director.PhaseAt(r.elapsed).Start)] = true
		direction := []rl.Vector2{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}[(int(r.elapsed)/4)%4]
		if r.bossSpawned {
			direction = rl.Vector2{}
		}
		g.advancePlaying(0.05, direction)
		if r.boss != nil {
			if boss != nil && boss != r.boss {
				return r.snapshot(), fmt.Errorf("boss spawned more than once")
			}
			boss = r.boss
			bossStates[r.bossBrain.State] = true
		}
		if !world.Collision.CanPlace(r.player.SpriteBounds(), r.player.Collider) {
			return r.snapshot(), fmt.Errorf("player placement failed at %.2f", r.elapsed)
		}
		for _, enemy := range r.enemies.Enemies() {
			if !world.Collision.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
				return r.snapshot(), fmt.Errorf("enemy placement failed at %.2f", r.elapsed)
			}
		}
	}
	if g.state != StateVictory {
		hp := float32(0)
		if r.boss != nil {
			hp = r.boss.Health.Current()
		}
		return r.snapshot(), fmt.Errorf("no victory: state=%d time=%.2f level=%d bossHP=%.0f enemies=%d", g.state, r.elapsed, r.progress.Level, hp, r.enemies.Len())
	}
	stats := g.finish.stats
	for _, start := range []int{0, 120, 240, 360, 480} {
		if !observed[start] {
			return stats, fmt.Errorf("phase %d was skipped", start)
		}
	}
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		if stats.DamageByWeapon[id] <= 0 {
			return stats, fmt.Errorf("weapon %s did not damage enemies", id)
		}
	}
	for _, state := range []entity.BossState{entity.BossPursuit, entity.BossTelegraph, entity.BossCharge, entity.BossRecovery} {
		if !bossStates[state] {
			return stats, fmt.Errorf("boss skipped %s", state)
		}
	}
	if stats.Healing <= 0 {
		return stats, fmt.Errorf("no actual healing was exercised")
	}
	if !r.bossSpawned || r.boss == nil || r.boss.Alive() || stats.Level <= 1 || stats.XP <= 0 || g.run != nil {
		return stats, fmt.Errorf("victory lifecycle incomplete")
	}
	g.advancePlaying(20, rl.Vector2{})
	if g.finish.stats.Duration != stats.Duration {
		return stats, fmt.Errorf("victory did not freeze")
	}
	return stats, nil
}

func verifySimultaneousDeath(world *map_maker.WorldMap) error {
	g := newGame(world)
	g.transition(StatePlaying)
	r := g.run
	r.elapsed = 480
	r.ensureBoss(world)
	if r.boss == nil {
		return fmt.Errorf("boss placement failed")
	}
	r.boss.Position = r.player.Position.Add(rl.Vector2{X: 20})
	if !world.Collision.CanPlace(r.boss.SpriteBounds(), r.boss.Collider) {
		return fmt.Errorf("simultaneous death fixture overlaps map solid")
	}
	r.boss.Health = combat.NewHealth(1)
	enemy, err := r.enemies.Spawn(entity.Wolf, r.player.Position, world.Collision)
	if err != nil {
		return err
	}
	enemy.Health = combat.NewHealth(1000)
	enemy.Stats.ContactDamage = 1000
	r.weapons.Equip(combat.RiverPulse)
	g.advancePlaying(0, rl.Vector2{})
	if r.boss.Alive() || r.player.Health.Alive() || g.state != StateDefeat || g.finish.victory || g.finish.stats.DamageTaken != 100 {
		return fmt.Errorf("simultaneous death precedence failed")
	}
	return nil
}

func verifyDefeat(world *map_maker.WorldMap) (RunStatistics, error) {
	g := newGame(world)
	g.transition(StatePlaying)
	r := g.run
	r.weapons = weapons.EmptyLoadout()
	e, err := r.enemies.Spawn(entity.Wolf, r.player.Position, world.Collision)
	if err != nil {
		return RunStatistics{}, err
	}
	e.Stats.ContactDamage = 1000
	g.advancePlaying(0, rl.Vector2{})
	if g.state != StateDefeat || g.run != nil || g.finish.stats.DamageTaken != 100 {
		return r.snapshot(), fmt.Errorf("lethal contact did not produce accurate defeat")
	}
	before := g.finish.stats
	g.advancePlaying(100, rl.Vector2{})
	if g.finish.stats.Duration != before.Duration || !g.transition(StateMenu) || g.run != nil {
		return before, fmt.Errorf("defeat freeze/menu failed")
	}
	return before, nil
}

func verifyQueueRestart(world *map_maker.WorldMap) error {
	g := newGame(world)
	g.transition(StatePlaying)
	r := g.run
	e, err := r.enemies.Spawn(entity.Larvae, r.player.Position, world.Collision)
	if err != nil {
		return err
	}
	r.pickups.Drop(999, r.player.Position, 2)
	r.projectiles.Spawn(weapons.Attack{Weapon: combat.PebbleLauncher, Origin: r.player.Position, Direction: rl.Vector2{X: 1}, Speed: 180, Range: 100, Damage: 8})
	r.feedback.death(r.player.Position)
	r.progress.Add(30)
	g.advancePlaying(1, rl.Vector2{})
	if g.state != StateLevelUp || r.progress.Pending < 2 {
		return fmt.Errorf("multiple upgrade queue missing")
	}
	version := r.choiceVersion
	position := e.Position
	g.transition(StatePaused)
	g.advancePlaying(500, rl.Vector2{X: 1})
	if r.elapsed != 0 || e.Position != position || r.bossSpawned || !g.transition(StateLevelUp) || r.choiceVersion != version {
		return fmt.Errorf("pause changed queued world or offer")
	}
	if r.chooseUpgrade(0, version+1) || g.transition(StatePlaying) {
		return fmt.Errorf("stale choice or skipped queue accepted")
	}
	for g.state == StateLevelUp {
		if !chooseVerificationUpgrade(g) {
			return fmt.Errorf("could not resolve queue")
		}
	}
	g.transition(StatePaused)
	g.transition(StateFinish)
	g.transition(StatePlaying)
	fresh := g.run
	if fresh == r || fresh.player == r.player || fresh.enemies == r.enemies || fresh.director == r.director || fresh.weapons == r.weapons || fresh.projectiles == r.projectiles || fresh.areas == r.areas || fresh.pickups == r.pickups || fresh.upgradeRNG == r.upgradeRNG {
		return fmt.Errorf("run system ownership leaked")
	}
	if fresh.enemies.Len() != 0 || len(fresh.pickups.Items()) != 0 || len(fresh.projectiles.Items()) != 0 || len(fresh.areas.Shells) != 0 || len(fresh.areas.Pulses) != 0 || len(fresh.deadIDs) != 0 || len(fresh.damageByWeapon) != 0 || len(fresh.feedback.items) != 0 || len(fresh.feedback.flashes) != 0 {
		return fmt.Errorf("run collections leaked")
	}
	if fresh.elapsed != 0 || fresh.progress.Level != 1 || fresh.progress.XP != 0 || fresh.progress.Pending != 0 || fresh.kills != 0 || fresh.won || fresh.bossSpawned || fresh.boss != nil || fresh.bossBrain != nil || fresh.choiceVersion != 0 || len(fresh.choices) != 0 || fresh.passives != (progression.Passives{}) || fresh.player.Health.Current() != 100 || len(fresh.weapons.Slots()) != 1 || fresh.weapons.Slots()[0].Level != 1 || fresh.weapons.Slots()[0].Remaining != 0 || fresh.spawner.Spawned != 0 {
		return fmt.Errorf("run values leaked")
	}
	first, err := fresh.enemies.Spawn(entity.Larvae, fresh.player.Position, world.Collision)
	if err != nil || first.ID != 1 {
		return fmt.Errorf("enemy IDs did not reset")
	}
	return nil
}
