package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/entity"
	"testing"
)

func TestRunDeathStopsSimulation(t *testing.T) {
	world := testWorld()
	game := newGame(world)
	game.transition(StatePlaying)
	run := game.run
	enemy, err := run.enemies.Spawn(entity.Wolf, run.player.Position, world.Collision)
	if err != nil {
		t.Fatal(err)
	}
	enemy.Stats.ContactDamage = 200
	run.Step(0, rl.Vector2{}, world)
	if run.player.Health.Alive() {
		t.Fatal("initial contact did not reach run health")
	}
	before, time := run.player.Position, run.elapsed
	run.Step(10, rl.Vector2{X: 1}, world)
	if run.elapsed != time || run.player.Position != before {
		t.Fatal("dead run must stop simulation clocks and movement")
	}
	game.transition(StateFinish)
	if !game.finish.defeated {
		t.Fatal("death hook must produce defeat screen")
	}
	game.transition(StatePlaying)
	if game.run.player.Health.Current() != 100 || game.run.player.Invulnerable() {
		t.Fatal("restart must reset health and cooldown")
	}
}
