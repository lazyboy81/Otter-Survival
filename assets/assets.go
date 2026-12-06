package assets

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	rectWidth  = 16
	rectHeight = 16
)

var GTextures map[string]rl.Texture2D

func Init() {
	GTextures = make(map[string]rl.Texture2D)

	GTextures["atlas"] = rl.LoadTexture("assets/pictures/Tiles/tilemap_packed.png")

	GTextures["player"] = rl.LoadTexture("assets/pictures/Players/tilemap_packed.png")
	GTextures["enemy"] = rl.LoadTexture("assets/pictures/Enemies/tilemap_packed.png")

}

func Deinit() {
	for _, v := range GTextures {
		rl.UnloadTexture(v)
	}
}
