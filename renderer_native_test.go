package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
	"otter-survival/assets"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"runtime"
	"strings"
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
	capture := func(suffix string) {
		t.Helper()
		image := rl.LoadImageFromTexture(r.ui.Texture)
		defer rl.UnloadImage(image)
		rl.ImageFlipVertical(image)
		if image.Width != screenWidth || image.Height != screenHeight {
			t.Fatal("incorrect UI target")
		}
		name := path
		if suffix != "" {
			name = strings.TrimSuffix(path, ".png") + suffix + ".png"
		}
		if !rl.ExportImage(*image, name) {
			t.Fatal("could not export render proof")
		}
	}
	capture("-menu")
	g.transition(StatePlaying)
	g.advancePlaying(1.0/60, rl.Vector2{})
	g.run.weapons.Equip(combat.OrbitingShells)
	g.run.weapons.Equip(combat.RiverPulse)
	g.run.elapsed = 480
	g.run.ensureBoss(world)
	if g.run.boss == nil {
		t.Fatal("boss not spawned for render check")
	}
	bossBounds := g.run.boss.SpriteBounds()
	bossBounds.X = g.run.player.Position.X - 70
	bossBounds.Y = g.run.player.Position.Y - 40
	spawn, ok := world.FindSpawn(bossBounds, g.run.boss.Collider)
	if !ok {
		t.Fatal("no clear boss position in render check")
	}
	g.run.boss.Position = rl.Vector2{X: spawn.X, Y: spawn.Y}
	g.run.bossBrain.State = entity.BossTelegraph
	g.run.bossBrain.Remaining = g.run.bossBrain.Config.TelegraphFor
	bossBody, playerBody := g.run.boss.CombatBounds(), g.run.player.CombatBounds()
	g.run.bossBrain.Direction = rl.Vector2{X: playerBody.X - bossBody.X, Y: playerBody.Y - bossBody.Y}.Normalize()
	g.run.Step(0.1, rl.Vector2{}, world)
	g.run.feedback.text(g.run.player.Position, "+5 XP", uiAccent)
	for _, size := range [][2]int{{1280, 720}, {1024, 768}, {800, 1000}} {
		rl.SetWindowSize(size[0], size[1])
		r.DrawFrame(g)
	}
	capture("")
	// Hidden GLFW windows can return a blank front buffer. Verify the exact same
	// presentation function into a native-sized GPU target instead.
	present := rl.LoadRenderTexture(800, 1000)
	defer rl.UnloadRenderTexture(present)
	rl.BeginTextureMode(present)
	r.drawPresentation(800, 1000)
	rl.EndTextureMode()
	screen := rl.LoadImageFromTexture(present.Texture)
	rl.ImageFlipVertical(screen)
	if rl.GetImageColor(*screen, 0, 0) != rl.Black {
		t.Error("letterbox corner was not black")
	}
	if rl.GetImageColor(*screen, 400, 500) == rl.Black {
		t.Error("presentation content was blank")
	}
	if !rl.ExportImage(*screen, strings.TrimSuffix(path, ".png")+"-letterbox.png") {
		t.Error("screen export failed")
	}
	rl.UnloadImage(screen)
	g.run.progress.Add(30)
	g.advancePlaying(0, rl.Vector2{})
	r.DrawFrame(g)
	capture("-upgrade")
	g.transition(StatePaused)
	r.DrawFrame(g)
	capture("-pause")
	g.transition(StateLevelUp)
	for g.state == StateLevelUp {
		if !chooseVerificationUpgrade(g) {
			t.Fatal("choice failed")
		}
	}
	g.run.won = true
	g.advancePlaying(0, rl.Vector2{})
	r.DrawFrame(g)
	capture("-victory")
	g.transition(StatePlaying)
	g.run.player.Health.Kill()
	g.advancePlaying(0, rl.Vector2{})
	r.DrawFrame(g)
	capture("-defeat")
	g.transition(StateMenu)
	r.DrawFrame(g)
}
