package main

import rl "github.com/gen2brain/raylib-go/raylib"

type finishScreen struct {
	selected int
	duration float32
	defeated bool
	victory  bool
}

func (f *finishScreen) Update(g *Game) {
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.transition(StateMenu)
		return
	}
	switch updateMenu(&f.selected, screenButtons("Restart", "Main Menu")) {
	case 0:
		g.transition(StatePlaying)
	case 1:
		g.transition(StateMenu)
	}
}

func (f *finishScreen) Draw() {
	title := "RUN FINISHED"
	if f.defeated {
		title = "DEFEAT"
	}
	if f.victory {
		title = "VICTORY"
	}
	drawScreenFrame(title, "Time in the ruins: "+formatDuration(f.duration))
	drawMenu(screenButtons("Restart", "Main Menu"), f.selected)
	drawCenteredText("Every run is a fresh start.", 510, 20, uiMuted)
	drawMenuHelp()
}
