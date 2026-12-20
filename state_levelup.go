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
		g.transition(StateDefeat)
	} else if g.run.won {
		g.transition(StateVictory)
	} else if g.run.progress.Pending > 0 {
		g.transition(StateLevelUp)
	}
}

func (g *Game) updateLevelUp() {
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.transition(StatePaused)
		return
	}
	g.run.ensureChoices()
	selected := updateMenu(&g.upgradeSelection, g.choiceButtons())
	for i, key := range []int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree} {
		if i < len(g.run.choices) && rl.IsKeyPressed(key) {
			selected = i
		}
	}
	if selected >= 0 && g.run.chooseUpgrade(selected, g.run.choiceVersion) {
		g.upgradeSelection = 0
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
	buttons := g.choiceButtons()
	for i, choice := range g.run.choices {
		drawCard(buttons[i].bounds, buttons[i].label, choice.description, g.upgradeSelection == i)
	}
	drawCenteredText("1-3 or click to choose. The world is paused.", 650, 20, uiMuted)
}

func (g *Game) choiceButtons() []menuButton {
	buttons := make([]menuButton, len(g.run.choices))
	for i, choice := range g.run.choices {
		buttons[i] = menuButton{label: fmt.Sprintf("%d. %s", i+1, choice.label), bounds: rl.NewRectangle(screenWidth/2-310, float32(280+i*100), 620, 84)}
	}
	return buttons
}
