package main

import (
	"math"
	"otter-survival/assets"
	pl "otter-survival/entity/player"
	"otter-survival/map_maker"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  = 1280
	screenHeight = 720
	VWidth       = 320
	VHeight      = 180
)

func main() {
	rl.SetConfigFlags(rl.FlagVsyncHint)

	rl.InitAudioDevice()
	rl.InitWindow(int32(screenWidth), int32(screenHeight), "otter survival")
	rl.SetTargetFPS(60)

	assets.Init()
	defer assets.Deinit()

	virtualWindow := rl.LoadRenderTexture(int32(VWidth), int32(VHeight))
	defer rl.UnloadRenderTexture(virtualWindow)

	srcTexture := rl.NewRectangle(0, 0, float32(VWidth), float32(-VHeight))
	dstTexture := rl.NewRectangle(0, 0, float32(screenWidth), float32(screenHeight))

	player := pl.NewPlayer(float32(screenWidth/2-8), float32(screenHeight/2-8), pl.Otter)

	camera := rl.NewCamera2D(
		rl.NewVector2(float32(VWidth/2), float32(VHeight/2)),
		rl.NewVector2(player.X+12, player.Y+12),
		0.0,
		1.0,
	)

	tiles := map_maker.GenerateMap(screenWidth, screenHeight)

	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime())
		camera.Target.X = float32(math.Round(float64(player.X + 12)))
		camera.Target.Y = float32(math.Round(float64(player.Y + 12)))

		rl.BeginTextureMode(virtualWindow)
		rl.ClearBackground(rl.Black)

		rl.BeginMode2D(camera)

		tiles.RenderBasedOnViewport(VWidth, VHeight, screenWidth, screenHeight, camera)

		rl.DrawLine(int32(camera.Target.X), int32(-screenHeight*10), int32(camera.Target.X), int32(screenHeight*10), rl.Green)
		rl.DrawLine(int32(-screenWidth*10), int32(camera.Target.Y), int32(screenWidth*10), int32(camera.Target.Y), rl.Green)

		player.Render()

		rl.EndMode2D()

		rl.EndTextureMode()

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.DrawTexturePro(virtualWindow.Texture, srcTexture, dstTexture, rl.Vector2{}, 0, rl.White)

		rl.EndDrawing()
	}

	rl.CloseWindow()
	rl.CloseAudioDevice()
}
