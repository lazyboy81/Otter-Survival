package main

import (
	"math"
	"otter-survival/assets"
	"otter-survival/entity"
	"otter-survival/map_maker"
	"otter-survival/util"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth          = 1024
	screenHeight         = 768
	ratio        float32 = 4.0
)

func main() {
	rl.SetConfigFlags(rl.FlagVsyncHint)

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()
	rl.InitWindow(int32(screenWidth), int32(screenHeight), "otter survival")
	defer rl.CloseWindow()
	rl.SetTargetFPS(60)

	assets.Init()
	defer assets.Deinit()

	mp := map_maker.LoadMap()
	if mp == nil {
		return
	}

	player := entity.NewPlayer(float32(mp.MapWidth()/2-12), float32(mp.MapHeight()/2-12), entity.Otter)

	camera := rl.NewCamera2D(
		rl.NewVector2(float32(mp.MapWidth())/2, float32(mp.MapHeight())/2),
		rl.NewVector2(player.Position.X+float32(player.Width/2), player.Position.Y+float32(player.Height/2)),
		0.0,
		ratio,
	)

	for !rl.WindowShouldClose() {

		player.Update(rl.GetFrameTime(), screenWidth, screenHeight)

		updateCameraCoordinates(&camera, player, mp)

		for _, object := range *mp.Objects {
			object.Update(rl.GetFrameTime())
		}

		for _, object := range *mp.Objects {
			object.Collides(&player.Entity)
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		rl.BeginMode2D(camera)

		for _, tile := range *mp.RenderTiles {
			if tile.Name == "Foreground" {
				continue
			}
			tile.RenderBasedOnViewport(screenWidth, screenHeight, mp.Width, mp.Height, camera)
		}

		for _, object := range *mp.Objects {
			object.Render(&camera)
		}

		playerBaseY := float32(math.Round(float64(player.Position.Y))) + float32(player.Height)
		playerDrawn := false
		for _, prop := range mp.DepthProps {
			if !playerDrawn && playerBaseY < float32(prop.BaseY) {
				player.Render()
				playerDrawn = true
			}
			prop.Render()
		}
		if !playerDrawn {
			player.Render()
		}

		for _, tile := range *mp.RenderTiles {
			if tile.Name == "Foreground" {
				tile.RenderBasedOnViewport(screenWidth, screenHeight, mp.Width, mp.Height, camera)
			}
		}

		rl.EndMode2D()
		rl.EndDrawing()
	}
}

func updateCameraCoordinates(camera *rl.Camera2D, player *entity.Player, mp *map_maker.WorldMap) {
	playerX := math.Round(float64(player.Position.X + float32(player.Width/2)))
	playerY := math.Round(float64(player.Position.Y + float32(player.Height/2)))

	halfWidth := float32(mp.MapWidth()) / (2 * ratio)
	halfHeight := float32(mp.MapHeight()) / (2 * ratio)

	// Calculate valid camera target boundaries
	minX := halfWidth
	maxX := float32(mp.MapWidth()) - halfWidth

	minY := halfHeight
	maxY := float32(mp.MapHeight()) - halfHeight

	// Clamp to screen edges
	// Restrict the camera target
	camera.Target.X = util.ClampFloat32(playerX, float64(minX), float64(maxX))
	camera.Target.Y = util.ClampFloat32(playerY, float64(minY), float64(maxY))
}
