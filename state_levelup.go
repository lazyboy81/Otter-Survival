package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *Game) advancePlaying(dt float32, direction rl.Vector2) {
	if g.state != StatePlaying {
		return
	}
	g.run.Step(dt, direction, g.world)
	if !g.run.player.Health.Alive() {
		g.transition(StateFinish)
	} else if g.run.progress.Pending > 0 {
		g.transition(StateLevelUp)
	}
}

func (g *Game) updateLevelUp() {
	selected := 0
	if updateMenu(&selected, screenButtons("Recover 20 HP")) == 0 {
		g.run.player.Health.Heal(20)
		g.run.progress.Resolve()
		if g.run.progress.Pending == 0 {
			g.transition(StatePlaying)
		}
	}
}

func (g *Game) drawLevelUp() {
	g.drawPlaying()
	rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.Color{A: 210})
	drawCenteredText("LEVEL UP", 180, 40, uiText)
	drawCenteredText(fmt.Sprintf("Level %d", g.run.progress.Level-g.run.progress.Pending+1), 244, 24, uiAccent)
	drawMenu(screenButtons("Recover 20 HP"), 0)
}
