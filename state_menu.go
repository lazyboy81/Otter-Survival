package main

import rl "github.com/gen2brain/raylib-go/raylib"

type menuScreen struct {
	selected int
}

func (m *menuScreen) Update(g *Game) {
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.quit = true
		return
	}
	switch updateMenu(&m.selected, screenButtons("Play", "Quit")) {
	case 0:
		g.transition(StatePlaying)
	case 1:
		g.quit = true
	}
}

func (m *menuScreen) Draw() {
	drawScreenFrame("OTTER SURVIVAL", "Explore the Tideline Ruins.")
	drawMenu(screenButtons("Play", "Quit"), m.selected)
	drawCenteredText("WASD to move during a run", 510, 20, uiMuted)
	drawMenuHelp()
}
