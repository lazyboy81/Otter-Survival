package main

import (
	"otter-survival/assets"
	"otter-survival/entity"
	"otter-survival/map_maker"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  = 1280
	screenHeight = 720
	VWidth       = 512
	VHeight      = 288
)

func main() {
	rl.SetConfigFlags(rl.FlagVsyncHint)

	rl.InitAudioDevice()
	rl.InitWindow(int32(screenWidth), int32(screenHeight), "otter survival")
	rl.SetTargetFPS(60)

	assets.Init()
	defer assets.Deinit()
	map_maker.Init()

	virtualWindow := rl.LoadRenderTexture(int32(VWidth), int32(VHeight))
	defer rl.UnloadRenderTexture(virtualWindow)

	srcTexture := rl.NewRectangle(0, 0, float32(VWidth), float32(-VHeight))
	dstTexture := rl.NewRectangle(0, 0, float32(screenWidth), float32(screenHeight))

	player := entity.NewPlayer(float32(VWidth/2-8), float32(VHeight/2-8), entity.Otter)

	//map_maker.GenerateMap(screenWidth, screenHeight)
	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime())

		rl.BeginTextureMode(virtualWindow)
		rl.ClearBackground(rl.Black)

		player.Render()

		rl.EndTextureMode()

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.DrawTexturePro(virtualWindow.Texture, srcTexture, dstTexture, rl.Vector2{}, 0, rl.White)

		rl.EndDrawing()
	}

	rl.CloseWindow()
	rl.CloseAudioDevice()
}
