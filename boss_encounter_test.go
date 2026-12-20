package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/entity"
	"testing"
)

func TestActiveBossBoundaryAndSingleSpawn(t *testing.T) {
	world := testWorld()
	run := newRun(world)
	ordinary, _ := run.enemies.Spawn(entity.Larvae, rl.Vector2{X: 50, Y: 50}, world.Collision)
	run.elapsed = 479.8
	run.Step(0.1, rl.Vector2{}, world)
	if run.bossSpawned {
		t.Fatal("boss spawned before threshold")
	}
	run.Step(0.2, rl.Vector2{}, world)
	if !run.bossSpawned || run.boss == nil || !world.Collision.CanPlace(run.boss.SpriteBounds(), run.boss.Collider) || !ordinary.Alive() {
		t.Fatal("boss placement or preserved ordinary enemies failed")
	}
	boss := run.boss
	run.Step(0.2, rl.Vector2{}, world)
	count := 0
	for _, enemy := range run.enemies.Enemies() {
		if enemy.IsBoss {
			count++
		}
	}
	if boss != run.boss || count != 1 || run.spawner.Config().Interval != 1.5 {
		t.Fatal("boss repeated or reduced spawning not applied")
	}
}

func TestFrozenModesDoNotTriggerBoss(t *testing.T) {
	game := newGame(testWorld())
	game.transition(StatePlaying)
	game.run.elapsed = 479.9
	game.transition(StatePaused)
	game.advancePlaying(20, rl.Vector2{})
	if game.run.elapsed != 479.9 || game.run.bossSpawned {
		t.Fatal("paused clock triggered boss")
	}
	game.transition(StatePlaying)
	game.run.progress.Add(5)
	game.advancePlaying(20, rl.Vector2{})
	if game.state != StateLevelUp || game.run.elapsed != 479.9 || game.run.bossSpawned {
		t.Fatal("upgrade clock triggered boss")
	}
}
