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
)

func main() {
	rl.SetConfigFlags(rl.FlagVsyncHint)

	rl.InitAudioDevice()
	rl.InitWindow(int32(screenWidth), int32(screenHeight), "otter survival")
	rl.SetTargetFPS(60)

	assets.Init()
	defer assets.Deinit()

	player := entity.NewPlayer(float32(screenWidth/2-8), float32(screenHeight/2-8), entity.Otter)

	camera := rl.NewCamera2D(
		rl.NewVector2(float32(rl.GetRenderWidth()/2), float32(rl.GetRenderHeight()/2)),
		rl.NewVector2(player.X+12, player.Y+12),
		0.0,
		3.0,
	)

	//tiles := map_maker.GenerateMap(VWidth, VHeight)

	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime())
		camera.Target.X = player.X + 12
		camera.Target.Y = player.Y + 12

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.DrawText(fmt.Sprintf("player x: %f, y: %f", player.X, player.Y), 20, 20, 20, rl.White)
		rl.DrawText(fmt.Sprintf("camera x: %f, y: %f", camera.Target.X, camera.Target.Y), 20, 40, 20, rl.White)

		rl.BeginMode2D(camera)

		player.Render()

		rl.DrawLine(int32(camera.Target.X), int32(-screenHeight*10), int32(camera.Target.X), int32(screenHeight*10), rl.Green)
		rl.DrawLine(int32(-screenWidth*10), int32(camera.Target.Y), int32(screenWidth*10), int32(camera.Target.Y), rl.Green)

		rl.EndMode2D()
		rl.EndDrawing()
	}

	rl.CloseWindow()
	rl.CloseAudioDevice()
}
