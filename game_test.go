package main

import (
	"math/rand"
	"testing"

	"otter-survival/collision"
	"otter-survival/map_maker"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func testWorld() *map_maker.WorldMap {
	return &map_maker.WorldMap{
		Width: 64, Height: 48, TileWidth: 16, TileHeight: 16,
		Collision: collision.World{Bounds: collision.Rect{Width: 1024, Height: 768}},
	}
}

func TestRunLifecycle(t *testing.T) {
	world := testWorld()
	game := newGame(world)
	if game.state != StateMenu || game.run != nil {
		t.Fatal("application must start at the menu without an active run")
	}
	if game.transition(StateFinish) {
		t.Fatal("cannot finish before starting a run")
	}
	if !game.transition(StatePlaying) {
		t.Fatal("Play must start a run")
	}
	first := game.run
	spawn := first.player.Position
	camera := first.camera
	first.elapsed = 83.5
	first.player.Position = rl.Vector2{X: 1, Y: 2}
	first.player.Frames.X = 48
	first.camera.Target.X = 200
	first.debugCollision = true

	if game.transition(StatePlaying) || game.transition(StateMenu) || game.transition(GameState(255)) {
		t.Fatal("invalid transitions during play must be rejected")
	}
	if game.run != first || game.run.elapsed != 83.5 {
		t.Fatal("rejected transitions must preserve the current run")
	}
	if !game.transition(StateFinish) || game.run != nil || game.finish.duration != 83.5 {
		t.Fatal("Finish must save the duration and release the run")
	}
	game.finish.selected = 1
	if !game.transition(StatePlaying) {
		t.Fatal("Restart must start a run")
	}
	if game.run == first || game.run.player == first.player {
		t.Fatal("Restart must create fresh gameplay objects")
	}
	if game.run.elapsed != 0 || game.run.player.Position != spawn || game.run.camera != camera || game.run.player.Frames.X != 0 {
		t.Fatal("Restart must reset the timer, position, camera and animation")
	}
	if game.run.debugCollision {
		t.Fatal("Restart must reset the collision overlay")
	}
	if game.world != world {
		t.Fatal("restarting must retain the shared static map")
	}
	game.transition(StateFinish)
	game.menu.selected = 1
	if !game.transition(StateMenu) || game.run != nil || game.menu.selected != 0 {
		t.Fatal("Main Menu must discard the run and reset menu focus")
	}
	game.transition(StatePlaying)
	game.transition(StateFinish)
	if game.finish.duration != 0 || game.finish.selected != 0 {
		t.Fatal("previous finish-screen values must not leak into a new result")
	}
}

func TestBlockedPlayerSpawn(t *testing.T) {
	world := testWorld()
	world.Collision.Solids = []collision.Rect{world.Collision.Bounds}
	game := newGame(world)
	if game.transition(StatePlaying) || game.state != StateMenu || game.run != nil || game.runError == "" {
		t.Fatal("a fully blocked map must report a spawn failure and remain at the menu")
	}
	world.Collision.Solids = nil
	if !game.transition(StatePlaying) || game.runError != "" {
		t.Fatal("a successful start must clear the previous spawn error")
	}
}

func TestArenaPlayerMovement(t *testing.T) {
	world := map_maker.LoadMap()
	if world == nil {
		t.Fatal("arena did not load")
	}
	run := newRun(world)
	if run == nil || !world.Collision.CanPlace(run.player.SpriteBounds(), run.player.Collider) {
		t.Fatal("arena must provide a valid player spawn")
	}
	rng := rand.New(rand.NewSource(164))
	for range 1000 {
		run.player.Move(rng.Float32()*200-100, rng.Float32()*200-100, world.Collision)
		if !world.Collision.CanPlace(run.player.SpriteBounds(), run.player.Collider) {
			t.Fatalf("arena movement produced an invalid position: %+v", run.player.Position)
		}
	}
}

func TestCameraBounds(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		target, world, viewport, zoom, want float32
	}{
		{"left edge", 0, 2048, 1024, 4, 128},
		{"right edge", 2048, 2048, 1024, 4, 1920},
		{"pixel alignment", 700.4, 2048, 1024, 4, 700},
		{"small map", 10, 100, 1024, 4, 50},
		{"exact fit", 10, 256, 1024, 4, 128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampCameraAxis(tc.target, tc.world, tc.viewport, tc.zoom); got != tc.want {
				t.Fatalf("camera target = %v, want %v", got, tc.want)
			}
		})
	}
}
