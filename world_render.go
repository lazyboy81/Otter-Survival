package main

import (
	"sort"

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
			actors = append(actors, depthActor{baseY: enemy.PixelPosition().Y + float32(enemy.Height), draw: enemy.Render})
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
