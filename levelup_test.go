package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestLevelUpFreezesEntireRun(t *testing.T) {
	game := newGame(testWorld())
	game.transition(StatePlaying)
	run := game.run
	run.progress.Add(20)
	game.advancePlaying(1, rl.Vector2{X: 1})
	if game.state != StateLevelUp || run.elapsed != 0 || run.progress.Pending != 2 {
		t.Fatal("queued level-ups must enter a frozen state")
	}
	position, spawned := run.player.Position, run.spawner.Spawned
	run.Step(10, rl.Vector2{X: 1}, game.world)
	if run.elapsed != 0 || run.player.Position != position || run.spawner.Spawned != spawned {
		t.Fatal("world advanced during choices")
	}
	run.progress.Resolve()
	if game.transition(StatePlaying) {
		t.Fatal("cannot resume with outstanding choices")
	}
	run.progress.Resolve()
	if !game.transition(StatePlaying) || game.run != run {
		t.Fatal("resuming must preserve the run")
	}
}
