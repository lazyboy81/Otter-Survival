package entity

import rl "github.com/gen2brain/raylib-go/raylib"

type Entity struct {
	Position      rl.Vector2
	Width, Height int
}

type GameObject struct {
	Entity
	texture                              rl.Texture2D
	frame                                int
	IsSolid, Collidable, Consumable, hit bool
	onCollide, onConsume                 func()
}

func (g *GameObject) Collides(target *Entity) {}

func (g *GameObject) Update(dt float32) {

}

func (g *GameObject) Render() {

}
