package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
	"otter-survival/assets"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"runtime"
	"testing"
)

// Opt-in: regular tests and CLI remain completely headless.
func TestNativeRender(t *testing.T) {
	path := os.Getenv("OTTER_RENDER_SMOKE")
	if path == "" {
		t.Skip("set OTTER_RENDER_SMOKE to an output PNG path for hidden-window GPU verification")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.SetConfigFlags(rl.FlagWindowHidden | rl.FlagWindowResizable)
	rl.InitWindow(screenWidth, screenHeight, "Otter render verification")
	defer rl.CloseWindow()
	assets.Init()
	defer assets.Deinit()
	r := newRenderer()
	defer r.Close()
	if r.world.ID == 0 || r.ui.ID == 0 {
		t.Fatal("render targets failed")
	}
	world, err := map_maker.ReadMap(map_maker.DefaultMapPath)
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(world)
	g.renderer = r
	r.DrawFrame(g)
	g.transition(StatePlaying)
	g.advancePlaying(1.0/60, rl.Vector2{})
	g.run.weapons.Equip(combat.OrbitingShells)
	g.run.weapons.Equip(combat.RiverPulse)
	g.run.elapsed = 480
	g.run.ensureBoss(world)
	if g.run.boss == nil {
		t.Fatal("boss not spawned for render check")
	}
	g.run.bossBrain.State = entity.BossTelegraph
	g.run.bossBrain.Direction = rl.Vector2{X: 1}
	g.run.feedback.text(g.run.player.Position, "+5 XP", uiAccent)
	for _, size := range [][2]int{{1280, 720}, {1024, 768}, {800, 1000}} {
		rl.SetWindowSize(size[0], size[1])
		r.DrawFrame(g)
	}
	image := rl.LoadImageFromTexture(r.ui.Texture)
	defer rl.UnloadImage(image)
	rl.ImageFlipVertical(image)
	if image.Width != screenWidth || image.Height != screenHeight {
		t.Fatal("incorrect UI target")
	}
	if !rl.ExportImage(*image, path) {
		t.Fatal("could not export render proof")
	}
}
