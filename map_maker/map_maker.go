package map_maker

import (
	"math"
	"otter-survival/assets"
	"otter-survival/util"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rectWidth  = 16
	rectHeight = 16
)

type Tile struct {
	tileSrc rl.Rectangle
}

type Tiles []Tile

func (t Tiles) RenderBasedOnViewport(VWidth, VHeight, mapWidth, mapHeight int, camera rl.Camera2D) {
	topLeft := rl.GetScreenToWorld2D(rl.NewVector2(0, 0), camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(VWidth), float32(VHeight)), camera)

	startCol := math.Floor(float64(topLeft.X / rectWidth))
	startRow := math.Floor(float64(topLeft.Y / rectHeight))

	endCol := math.Ceil(float64(bottomRight.X / rectWidth))
	endRow := math.Ceil(float64(bottomRight.Y / rectHeight))

	sC := util.Clamp(startCol, 0, float64(mapWidth))
	sR := util.Clamp(startRow, 0, float64(mapHeight))

	eC := util.Clamp(endCol, 0, float64(mapWidth))
	eR := util.Clamp(endRow, 0, float64(mapHeight))

	for row := sR; row < eR; row++ {
		for col := sC; col < eC; col++ {
			index := row*mapWidth + col
			worldX := col * rectWidth
			worldY := row * rectWidth
			rl.DrawTexturePro(
				assets.GTextures["land"],
				t[index].tileSrc,
				rl.NewRectangle(float32(worldX), float32(worldY), rectWidth, rectHeight),
				rl.NewVector2(0, 0),
				0,
				rl.White,
			)
		}
	}
}

func GenerateMap(width, height int) Tiles {
	result := make(Tiles, 0, width*height)

	tileSrc := rl.NewRectangle(0, 0, rectWidth, rectHeight)
	tileSrc.X = rectWidth * 4
	tileSrc.Y = rectHeight * 11
	for i := 0; i < width*height; i++ {
		result = append(result, Tile{tileSrc: tileSrc})
	}

	return result
}
