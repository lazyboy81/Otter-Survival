package map_maker

import (
	"otter-survival/assets"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rectWidth  = 16
	rectHeight = 16
)

type Tile struct {
	tileSrc  rl.Rectangle
	tileDest rl.Rectangle
}

type Tiles []Tile

func (t Tiles) Render() {
	for _, tile := range t {
		rl.DrawTexturePro(assets.GTextures["stone"], tile.tileSrc, tile.tileDest, rl.NewVector2(0, 0), 0, rl.White)
	}
}

func GenerateMap(width, height int) Tiles {
	result := make(Tiles, width*height)

	tileSrc := rl.NewRectangle(0, 0, rectWidth, rectHeight)
	tileSrc.X = rectWidth * 0
	tileSrc.Y = rectHeight * 3
	for i := 0; i < width*height; i++ {
		tileDest := rl.NewRectangle(0, 0, rectWidth, rectHeight)
		tileDest.X = rectWidth * float32(i%width)
		tileDest.Y = rectHeight * float32(i/width)
		result = append(result, Tile{tileSrc: tileSrc, tileDest: tileDest})
	}

	return result
}
