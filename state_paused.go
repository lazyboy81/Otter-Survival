package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *Game) updatePaused() {
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.transition(g.resumeState)
		return
	}
	switch updateMenu(&g.pauseSelection, screenButtons("Resume", "Restart", "Main Menu")) {
	case 0:
		g.transition(g.resumeState)
	case 1:
		g.transition(StateFinish)
		g.transition(StatePlaying)
	case 2:
		g.transition(StateMenu)
	}
}

func (g *Game) drawPaused() {
	g.drawPlaying()
	rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.Color{A: 220})
	drawCenteredText("PAUSED", 170, 40, uiText)
	drawCenteredText(fmt.Sprintf("Level %d  |  HP %.0f/%.0f", g.run.progress.Level, g.run.player.Health.Current(), g.run.player.Health.Max()), 240, 20, uiAccent)
	drawMenu(screenButtons("Resume", "Restart", "Main Menu"), g.pauseSelection)
	for i, slot := range g.run.weapons.Slots() {
		drawCenteredText(fmt.Sprintf("%s Lv.%d", weaponName(slot.ID), slot.Level), int32(570+i*30), 20, uiMuted)
	}
}
