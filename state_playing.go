package main

import (
	"fmt"
	"math"
	"math/rand"
	"otter-survival/collision"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"otter-survival/pickups"
	"otter-survival/progression"
	"otter-survival/spawning"
	"otter-survival/weapons"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Run holds only data that is reset when Play or Restart is selected.
type Run struct {
	player         *entity.Player
	enemies        *entity.EnemyManager
	spawner        *spawning.Spawner
	director       *spawning.Director
	weapons        *weapons.Loadout
	attacks        []weapons.Attack
	projectiles    *weapons.Projectiles
	areas          *weapons.Areas
	hits           []weapons.HitEvent
	deaths         []DeathRecord
	deadIDs        map[entity.EnemyID]bool
	damageByWeapon map[combat.WeaponID]float32
	kills          int
	damageTaken    float32
	healing        float32
	feedback       feedbackSystem
	pickups        *pickups.System
	xp             float64
	passives       progression.Passives
	progress       progression.Curve
	choices        []upgradeChoice
	choiceVersion  uint64
	upgradeRNG     *rand.Rand
	won            bool
	boss           *entity.Enemy
	bossSpawned    bool
	bossBrain      *entity.BossController
	camera         rl.Camera2D
	elapsed        float32
	debugCollision bool
}

func newRun(world *map_maker.WorldMap) *Run {
	player := entity.NewPlayer(0, 0, entity.Otter)
	player.Position = rl.NewVector2(
		float32(world.MapWidth()-player.Width)/2,
		float32(world.MapHeight()-player.Height)/2,
	)
	spawn, ok := world.FindSpawn(player.SpriteBounds(), player.Collider)
	if !ok {
		return nil
	}
	player.Position.X, player.Position.Y = spawn.X, spawn.Y
	director, err := spawning.NewDirector(spawning.DefaultPhases(), 166)
	if err != nil {
		return nil
	}
	run := &Run{
		player:         player,
		enemies:        entity.NewEnemyManager(player),
		spawner:        director.Spawner,
		director:       director,
		weapons:        weapons.NewLoadout(),
		projectiles:    &weapons.Projectiles{},
		areas:          &weapons.Areas{},
		deadIDs:        make(map[entity.EnemyID]bool),
		damageByWeapon: make(map[combat.WeaponID]float32),
		pickups:        pickups.New(pickups.DefaultConfig(), rand.New(rand.NewSource(177))),
		progress:       progression.NewCurve(5, 3),
		upgradeRNG:     rand.New(rand.NewSource(181)),
		camera: rl.NewCamera2D(
			rl.NewVector2(worldWidth/2, worldHeight/2),
			player.Position, 0, ratio,
		),
	}
	updateCameraCoordinates(&run.camera, player, world)
	run.applyStats()
	return run
}

func endRunButton() menuButton {
	return menuButton{"End run", rl.NewRectangle(screenWidth-174, 20, 154, 44)}
}

func (g *Game) updatePlaying(dt float32) {
	button := endRunButton()
	endClicked := rl.IsMouseButtonPressed(rl.MouseButtonLeft) &&
		mouseOver(button.bounds)
	// A manual ending until player death and boss victory are implemented.
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.transition(StatePaused)
		return
	}
	if endClicked {
		g.transition(StateFinish)
		return
	}
	run := g.run
	if rl.IsKeyPressed(rl.KeyF3) {
		run.debugCollision = !run.debugCollision
	}
	g.advancePlaying(dt, movementInput())
}

// Step is shared by the live game and headless simulation; it never polls input.
func (r *Run) Step(dt float32, direction rl.Vector2, world *map_maker.WorldMap) {
	r.deaths = r.deaths[:0]
	r.hits = nil
	if !r.player.Health.Alive() || r.won || r.progress.Pending > 0 || dt < 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return
	}
	r.elapsed += dt
	r.feedback.update(dt)
	r.player.TickInvulnerability(dt)
	r.player.Update(dt, direction, world.Collision)
	updateCameraCoordinates(&r.camera, r.player, world)
	r.enemies.RemoveDead()
	r.enemies.Update(dt, world.Collision)
	// New spawns do not move until the next frame, preserving offscreen placement.
	r.director.Update(dt, r.elapsed, map_maker.ViewBounds(worldWidth, worldHeight, r.camera), world.Collision, r.enemies)
	r.ensureBoss(world)
	if r.bossBrain != nil {
		r.bossBrain.Update(dt, world.Collision)
	}
	r.attacks = r.weapons.Update(dt, r.player, r.enemies.Enemies())
	for _, attack := range r.attacks {
		r.projectiles.Spawn(attack)
	}
	r.hits = r.projectiles.Update(dt, world.Collision, r.enemies.Enemies())
	r.hits = append(r.hits, r.areas.Update(dt, r.weapons, r.player, r.enemies.Enemies(), r.attacks)...)
	r.recordHits()
	if r.bossBrain != nil {
		r.recordPlayerHit(r.bossBrain.ApplyChargeContact())
	}
	for _, death := range r.deaths {
		r.pickups.Drop(uint64(death.EnemyID), death.Position, death.XP)
	}
	for _, enemy := range r.enemies.Enemies() {
		r.recordPlayerHit(r.player.ReceiveContact(enemy))
	}
	collected := r.pickups.Update(dt, r.player)
	r.healing += collected.Healing
	body := r.player.CombatBounds()
	position := rl.Vector2{X: body.X, Y: body.Y}
	if collected.XP > 0 {
		r.feedback.text(position, fmt.Sprintf("+%d XP", collected.XP), uiAccent)
	}
	if collected.Healing > 0 {
		r.feedback.text(position, fmt.Sprintf("+%.0f HP", collected.Healing), rl.Lime)
	}
	if r.bossBrain != nil {
		r.bossBrain.ObserveDeath()
		if !r.boss.Alive() {
			r.won = r.player.Health.Alive()
		}
	}
	r.progress.Add(float64(collected.XP) * r.passives.Stats().XP)
	r.xp = r.progress.Total
	r.enemies.RemoveDead()
}

func movementInput() rl.Vector2 {
	direction := rl.Vector2{}
	if rl.IsKeyDown(rl.KeyA) {
		direction.X--
	}
	if rl.IsKeyDown(rl.KeyD) {
		direction.X++
	}
	if rl.IsKeyDown(rl.KeyW) {
		direction.Y--
	}
	if rl.IsKeyDown(rl.KeyS) {
		direction.Y++
	}
	return direction
}

func (g *Game) drawWorld() {
	run, world := g.run, g.world
	rl.ClearBackground(rl.Black)
	rl.BeginMode2D(run.camera)
	for _, tile := range *world.RenderTiles {
		if tile.Name != "Foreground" {
			tile.RenderBasedOnViewport(worldWidth, worldHeight, world.Width, world.Height, run.camera)
		}
	}
	for _, item := range run.pickups.Items() {
		color := uiAccent
		radius := float32(2)
		if item.Kind == pickups.Healing {
			color = rl.Red
			radius = 3
		}
		rl.DrawCircleV(item.Position, radius, color)
	}
	if run.bossBrain != nil && run.bossBrain.State == entity.BossTelegraph {
		body := run.boss.CombatBounds()
		origin := rl.Vector2{X: body.X, Y: body.Y}
		end := origin.Add(run.bossBrain.Direction.Scale(run.bossBrain.Config.ChargeSpeed * run.bossBrain.Config.ChargeFor))
		rl.DrawLineEx(origin, end, 4, rl.Color{R: 255, G: 80, B: 60, A: 180})
		back := end.Subtract(run.bossBrain.Direction.Scale(8))
		side := rl.Vector2{X: -run.bossBrain.Direction.Y * 5, Y: run.bossBrain.Direction.X * 5}
		rl.DrawLineEx(back.Add(side), end, 2, rl.Yellow)
		rl.DrawLineEx(back.Subtract(side), end, 2, rl.Yellow)
		rl.DrawCircleLines(int32(body.X), int32(body.Y), body.Radius+4, rl.Red)
	}
	run.drawActorsAndProps(world)
	for _, tile := range *world.RenderTiles {
		if tile.Name == "Foreground" {
			tile.RenderBasedOnViewport(worldWidth, worldHeight, world.Width, world.Height, run.camera)
		}
	}
	if run.debugCollision {
		// Debug geometry is drawn after gameplay objects.
		drawCollisionRect(world.Collision.Bounds, rl.Gold, run.camera.Zoom)
		for _, solid := range world.Collision.Solids {
			drawCollisionRect(solid, rl.Red, run.camera.Zoom)
		}
		drawCollisionRect(run.player.SpriteBounds(), rl.SkyBlue, run.camera.Zoom)
		drawCollisionRect(run.player.CollisionBounds(), rl.Lime, run.camera.Zoom)
		for _, enemy := range run.enemies.Enemies() {
			if enemy.Alive() {
				drawCollisionRect(enemy.SpriteBounds(), rl.SkyBlue, run.camera.Zoom)
				drawCollisionRect(enemy.CollisionBounds(), rl.Lime, run.camera.Zoom)
			}
		}
	}
	for _, shell := range run.areas.Shells {
		rl.DrawCircleV(rl.Vector2{X: shell.X, Y: shell.Y}, shell.Radius, uiAccent)
		rl.DrawCircleLines(int32(shell.X), int32(shell.Y), shell.Radius, uiText)
	}
	for _, pulse := range run.areas.Pulses {
		radius := pulse.Radius * (1 - pulse.Remaining/0.3)
		rl.DrawCircleLines(int32(pulse.Origin.X), int32(pulse.Origin.Y), radius, rl.SkyBlue)
		rl.DrawCircleLines(int32(pulse.Origin.X), int32(pulse.Origin.Y), max(float32(0), radius-2), uiAccent)
	}
	for _, projectile := range run.projectiles.Items() {
		rl.DrawLineEx(projectile.Position.Subtract(projectile.Direction.Scale(5)), projectile.Position, 1, rl.Gold)
		rl.DrawCircleV(projectile.Position, projectile.Radius, uiText)
	}
	run.feedback.draw()
	rl.EndMode2D()
}

func (g *Game) drawPlaying() {
	run := g.run
	rl.ClearBackground(rl.Black)
	if g.renderer != nil {
		drawTarget(g.renderer.world, rl.NewRectangle(0, 0, screenWidth, screenHeight))
	}

	// UI stays in screen coordinates, outside the world camera.
	rl.DrawRectangle(20, 20, 250, 132, uiPanel)
	rl.DrawText("TIDELINE RUINS", 36, 30, 20, uiMuted)
	rl.DrawText(formatDuration(run.elapsed), 36, 56, 24, uiText)
	rl.DrawText(fmt.Sprintf("HP %.0f / %.0f", run.player.Health.Current(), run.player.Health.Max()), 36, 88, 20, uiText)
	rl.DrawText(fmt.Sprintf("Lv.%d  XP %.0f/%.0f", run.progress.Level, run.progress.XP, run.progress.Threshold()), 36, 112, 20, uiText)
	button := endRunButton()
	drawButton(button, mouseOver(button.bounds))
	rl.DrawRectangle(20, screenHeight-52, 550, 32, uiPanel)
	rl.DrawText("WASD: move  Esc: pause  F3: collision", 32, screenHeight-46, 20, uiText)
	if run.debugCollision {
		rl.DrawRectangle(290, 20, 520, 32, uiPanel)
		rl.DrawText("Red: solids  Green: feet  Blue: sprite", 302, 26, 20, uiText)
	}
}

func drawCollisionRect(rect collision.Rect, color rl.Color, zoom float32) {
	rl.DrawRectangleLinesEx(rl.NewRectangle(rect.X, rect.Y, rect.Width, rect.Height), 1/zoom, color)
}

func updateCameraCoordinates(camera *rl.Camera2D, player *entity.Player, world *map_maker.WorldMap) {
	camera.Target.X = clampCameraAxis(player.Position.X+float32(player.Width)/2, float32(world.MapWidth()), worldWidth, camera.Zoom)
	camera.Target.Y = clampCameraAxis(player.Position.Y+float32(player.Height)/2, float32(world.MapHeight()), worldHeight, camera.Zoom)
}

func clampCameraAxis(target, worldSize, viewportSize, zoom float32) float32 {
	halfView := viewportSize / (2 * zoom)
	if worldSize <= 2*halfView {
		return worldSize / 2
	}
	target = float32(math.Round(float64(target)))
	return max(halfView, min(target, worldSize-halfView))
}
