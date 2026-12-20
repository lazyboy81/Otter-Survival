package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/entity"
	"otter-survival/map_maker"
)

func (r *Run) ensureBoss(world *map_maker.WorldMap) {
	if r.bossSpawned || !r.director.BossDue(r.elapsed) {
		return
	}
	preview, err := entity.NewBoss(0, 0, r.player)
	if err != nil {
		return
	}
	view := map_maker.ViewBounds(screenWidth, screenHeight, r.camera)
	candidates := []rl.Vector2{{X: view.Right() + 48, Y: r.player.Position.Y}, {X: view.X - 96, Y: r.player.Position.Y}, {X: r.player.Position.X, Y: view.Bottom() + 48}, {X: r.player.Position.X, Y: view.Y - 96}}
	for y := 0; y <= world.MapHeight()-preview.Height; y += world.TileHeight {
		for x := 0; x <= world.MapWidth()-preview.Width; x += world.TileWidth {
			candidates = append(candidates, rl.Vector2{X: float32(x), Y: float32(y)})
		}
	}
	for _, position := range candidates {
		preview.Position = position
		if !world.Collision.CanPlace(preview.SpriteBounds(), preview.Collider) || preview.CombatBounds().Overlaps(r.player.CombatBounds()) {
			continue
		}
		blocked := false
		for _, enemy := range r.enemies.Enemies() {
			if enemy.Alive() && preview.SpriteBounds().Overlaps(enemy.SpriteBounds()) {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		boss, err := r.enemies.SpawnBoss(position.X, position.Y, world.Collision)
		if err != nil {
			continue
		}
		r.boss, r.bossSpawned = boss, true
		r.bossBrain = entity.NewBossController(boss)
		return
	}
}
