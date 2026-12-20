package main

import (
	"os"
	"otter-survival/assets"
	"otter-survival/map_maker"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 1280
	screenHeight = 720
	worldWidth   = 320
	worldHeight  = 180
	ratio        = 1.0
)

func main() {
	// Commands exit before any window, audio device or GPU texture is created.
	if len(os.Args) > 1 {
		os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
	}
	runGame()
}

func runGame() {
	rl.SetConfigFlags(rl.FlagVsyncHint | rl.FlagWindowResizable)
	rl.InitWindow(screenWidth, screenHeight, "Otter Survival")
	defer rl.CloseWindow()
	rl.SetWindowMinSize(640, 360)
	// Escape belongs to the active screen; the window close button still exits.
	rl.SetExitKey(rl.KeyNull)
	rl.SetTargetFPS(60)

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()
	assets.Init()
	defer assets.Deinit()

	world := map_maker.LoadMap()
	if world == nil {
		return
	}
	game := newGame(world)
	renderer := newRenderer()
	defer renderer.Close()
	game.renderer = renderer
	for !game.quit && !rl.WindowShouldClose() {
		game.Update(rl.GetFrameTime())
		renderer.DrawFrame(game)
	}
}
