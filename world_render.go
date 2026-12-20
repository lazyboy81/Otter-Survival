package main

import (
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/map_maker"
)

type depthActor struct {
	baseY float32
	draw  func()
}

func (r *Run) drawActorsAndProps(world *map_maker.WorldMap) {
	actors := []depthActor{{baseY: r.player.PixelPosition().Y + float32(r.player.Height), draw: r.player.Render}}
	for _, enemy := range r.enemies.Enemies() {
		if enemy.Alive() {
			tint := rl.White
			if r.feedback.flashes[enemy.ID] > 0 {
				tint = rl.Color{R: 255, G: 170, B: 170, A: 255}
			}
			actors = append(actors, depthActor{baseY: enemy.PixelPosition().Y + float32(enemy.Height), draw: func() { enemy.RenderTint(tint) }})
		}
	}
	sort.SliceStable(actors, func(i, j int) bool { return actors[i].baseY < actors[j].baseY })
	index := 0
	for _, prop := range world.DepthProps {
		for index < len(actors) && actors[index].baseY < float32(prop.BaseY) {
			actors[index].draw()
			index++
		}
		prop.Render()
	}
	for ; index < len(actors); index++ {
		actors[index].draw()
	}
}
