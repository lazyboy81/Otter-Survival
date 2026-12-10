package main

import (
	"math"
	"otter-survival/assets"
	"otter-survival/entity"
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

	var enemies []*entity.Enemy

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
		rl.NewVector2(player.Position.X+12, player.Position.Y+12),
		0.0,
		1.0,
	)

	enemies = map_maker.GenerateEnemies(VWidth, VHeight, player)
	width, height, tiles := map_maker.LoadMap()

	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime())
		for _, e := range enemies {
			e.Update(rl.GetFrameTime())
		}

		updateCameraCoordinates(&camera, player)

		rl.BeginTextureMode(virtualWindow)
		rl.ClearBackground(rl.Black)

		rl.BeginMode2D(camera)

		for _, tile := range *tiles {
			tile.RenderBasedOnViewport(VWidth, VHeight, width, height, camera)
		}

		player.Render()
		for _, e := range enemies {
			e.Render()
		}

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

func updateCameraCoordinates(camera *rl.Camera2D, player *entity.Player) {
	camera.Target.X = float32(math.Round(float64(player.Position.X + float32(player.Width/2))))
	camera.Target.Y = float32(math.Round(float64(player.Position.Y + float32(player.Height/2))))
}
