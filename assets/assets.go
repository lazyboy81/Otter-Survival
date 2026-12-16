package assets

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	rectWidth       = 16
	rectHeight      = 16
	TileAtlasPath   = "assets/pictures/Tiles/tilemap_packed.png"
	PlayerAtlasPath = "assets/pictures/Players/tilemap_packed.png"
	EnemyAtlasPath  = "assets/pictures/Enemies/tilemap_packed.png"
)

var GTextures map[string]rl.Texture2D

func Init() {
	GTextures = make(map[string]rl.Texture2D)

	GTextures["atlas"] = rl.LoadTexture(TileAtlasPath)

	GTextures["player"] = rl.LoadTexture(PlayerAtlasPath)
	GTextures["enemy"] = rl.LoadTexture(EnemyAtlasPath)

}

func Deinit() {
	for _, v := range GTextures {
		rl.UnloadTexture(v)
	}
}
