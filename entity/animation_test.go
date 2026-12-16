package entity

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/collision"
)

func TestPlayerInputAndAnimationWithoutDrawing(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	player := NewPlayer(100, 100, Otter)
	player.Update(1, rl.Vector2{X: 1, Y: 1}, world)
	if math.Abs(float64(player.Position.Distance(rl.Vector2{X: 100, Y: 100})-30)) > 0.001 {
		t.Fatal("player direction must be normalized in the shared update")
	}
	player = NewPlayer(100, 100, Otter)
	for _, x := range []float32{24, 48, 0} {
		player.Update(0.125, rl.Vector2{X: -1}, world)
		frame := player.SourceFrame()
		if frame.X != x || frame.Y != 24 || frame.Width != -24 || player.Frames.Width != 24 {
			t.Fatalf("animation must advance without drawing and flipping must not mutate it: %+v", frame)
		}
	}
	player.Update(0.125, rl.Vector2{}, world)
	if player.Frames.X != 0 {
		t.Fatal("idle must return to the first frame")
	}

	coarse, fine := NewPlayer(100, 100, Otter), NewPlayer(100, 100, Otter)
	coarse.Update(0.25, rl.Vector2{X: 1}, world)
	fine.Update(0.125, rl.Vector2{X: 1}, world)
	fine.Update(0.125, rl.Vector2{X: 1}, world)
	if coarse.SourceFrame() != fine.SourceFrame() || coarse.Position != fine.Position {
		t.Fatal("animation and movement must depend on simulated time rather than draw count")
	}
	enemy, err := NewEnemy(100, 100, Wolf, NewPlayer(200, 100, Otter))
	if err != nil {
		t.Fatal(err)
	}
	enemy.Update(0.125, world)
	if enemy.SourceFrame().X != 24 || enemy.SourceFrame().Y != 72 {
		t.Fatal("enemy animation must also advance without drawing")
	}
}
