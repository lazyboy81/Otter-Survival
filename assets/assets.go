package assets

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	rectWidth  = 16
	rectHeight = 16
)

var GTextures map[string]rl.Texture2D

func Init() {
	GTextures = make(map[string]rl.Texture2D)

	GTextures["sandy"] = rl.LoadTexture("assets/pictures/Tiles/sandy_terrain.png")
	GTextures["purple"] = rl.LoadTexture("assets/pictures/Tiles/purple_terrain.png")
	GTextures["teal"] = rl.LoadTexture("assets/pictures/Tiles/teal_terrain.png")
	GTextures["stone"] = rl.LoadTexture("assets/pictures/Tiles/stone_terrain.png")
	GTextures["urban"] = rl.LoadTexture("assets/pictures/Tiles/urban_props.png")
	GTextures["outdoor"] = rl.LoadTexture("assets/pictures/Tiles/outdoor_props.png")
	GTextures["fences"] = rl.LoadTexture("assets/pictures/Tiles/fences.png")
	GTextures["industrial"] = rl.LoadTexture("assets/pictures/Tiles/industrial_architecture.png")

	GTextures["player"] = rl.LoadTexture("assets/pictures/Players/Tilemap/tilemap_packed.png")

}

func Deinit() {
	for _, v := range GTextures {
		rl.UnloadTexture(v)
	}
}
