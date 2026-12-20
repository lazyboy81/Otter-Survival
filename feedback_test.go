package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/entity"
	"testing"
)

func TestFeedbackBoundedExpiryAndIsolation(t *testing.T) {
	r := newRun(testWorld())
	before := r.snapshot()
	position := r.player.Position
	for i := 0; i < 1000; i++ {
		r.feedback.hit(entity.EnemyID(i+1), position, 8)
		r.feedback.death(position)
	}
	if len(r.feedback.items) != maxFeedback || len(r.feedback.flashes) > maxFeedback {
		t.Fatal("unbounded feedback")
	}
	r.feedback.update(0.1)
	if len(r.feedback.items) == 0 {
		t.Fatal("feedback ended prematurely")
	}
	r.feedback.update(1)
	if len(r.feedback.items) != 0 || len(r.feedback.flashes) != 0 {
		t.Fatal("expired feedback retained")
	}
	if r.player.Position != position || r.snapshot().DamageDealt != before.DamageDealt || r.enemies.Len() != 0 {
		t.Fatal("visual events affected gameplay")
	}
	g := newGame(testWorld())
	g.transition(StatePlaying)
	g.run.feedback.text(rl.Vector2{}, "XP", rl.Green)
	g.transition(StatePaused)
	g.advancePlaying(1, rl.Vector2{})
	if g.run.feedback.items[0].remaining != 0.65 {
		t.Fatal("paused feedback advanced")
	}
	g.transition(StateFinish)
	g.transition(StatePlaying)
	if len(g.run.feedback.items) != 0 {
		t.Fatal("feedback leaked on restart")
	}
}
