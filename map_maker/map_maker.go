package map_maker

import (
	"otter-survival/assets"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rectWidth  = 16
	rectHeight = 16
)

var (
	tileSrc  rl.Rectangle
	tileDest rl.Rectangle
)

func Init() {
	tileSrc = rl.NewRectangle(0, 0, rectWidth, rectHeight)
	tileDest = rl.NewRectangle(0, 0, rectWidth, rectHeight)
}

func GenerateMap(width, height int) {
	tileSrc.X = rectWidth * 0
	tileSrc.Y = rectHeight * 3
	for i := 0; i < width*height; i++ {
		tileDest.X = rectWidth * float32(i%width)
		tileDest.Y = rectHeight * float32(i/width)
		rl.DrawTexturePro(assets.GTextures["stone"], tileSrc, tileDest, rl.NewVector2(0, 0), 0, rl.White)
	}
}
