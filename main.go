package main

import (
	"fmt"
	"otter-survival/assets"
	"otter-survival/entity"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  = 1280
	screenHeight = 720
	VWidth       = 640
	VHeight      = 360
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

	player := entity.NewPlayer(float32(screenWidth/2-8), float32(screenHeight/2-8), entity.Otter)

	camera := rl.NewCamera2D(
		rl.NewVector2(float32(VWidth/2), float32(VHeight/2)),
		rl.NewVector2(player.X+12, player.Y+12),
		0.0,
		1.0,
	)

	//tiles := map_maker.GenerateMap(VWidth, VHeight)

	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime())
		camera.Target.X = player.X + 12
		camera.Target.Y = player.Y + 12

		rl.BeginTextureMode(virtualWindow)
		rl.ClearBackground(rl.Black)

		rl.DrawText(fmt.Sprintf("player x: %f, y: %f", player.X, player.Y), 20, 20, 20, rl.White)
		rl.DrawText(fmt.Sprintf("camera x: %f, y: %f", camera.Target.X, camera.Target.Y), 20, 40, 20, rl.White)

		rl.BeginMode2D(camera)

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
