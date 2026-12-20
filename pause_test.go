package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestPauseResumeAndQueuedChoiceOwnership(t *testing.T) {
	game := newGame(testWorld())
	game.transition(StatePlaying)
	run := game.run
	if !game.transition(StatePaused) {
		t.Fatal("pause rejected")
	}
	game.advancePlaying(20, rl.Vector2{X: 1})
	if run.elapsed != 0 || run.spawner.Spawned != 0 {
		t.Fatal("paused world advanced")
	}
	if !game.transition(StatePlaying) || game.run != run {
		t.Fatal("resume must keep the run")
	}
	run.progress.Add(5)
	game.advancePlaying(1, rl.Vector2{})
	version := run.choiceVersion
	if game.state != StateLevelUp || !game.transition(StatePaused) || !game.transition(StateLevelUp) || run.choiceVersion != version {
		t.Fatal("pause must retain queued offer and token")
	}
	if game.transition(StatePlaying) {
		t.Fatal("cannot skip queued upgrades")
	}
	run.chooseUpgrade(0, run.choiceVersion)
	game.transition(StatePlaying)
	if game.transition(StateVictory) || game.transition(StateDefeat) {
		t.Fatal("illegal outcome transition accepted")
	}
	game.transition(StatePaused)
	game.transition(StateMenu)
	if game.run != nil || game.world == nil {
		t.Fatal("menu must release run while retaining application map")
	}
}
