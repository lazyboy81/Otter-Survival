package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/combat"
)

type finishScreen struct {
	selected int
	duration float32
	defeated bool
	victory  bool
	stats    RunStatistics
}

func (f *finishScreen) Update(g *Game) {
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.transition(StateMenu)
		return
	}
	switch updateMenu(&f.selected, finishButtons()) {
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
	rl.ClearBackground(uiBackground)
	drawCenteredText(title, 70, 40, uiText)
	s := f.stats
	lines := []string{
		"Time in the ruins: " + formatDuration(s.Duration),
		fmt.Sprintf("Level %d   Kills %d   XP %.1f", s.Level, s.Kills, s.XP),
		fmt.Sprintf("Damage dealt %.0f   Taken %.0f   Healing %.0f", s.DamageDealt, s.DamageTaken, s.Healing),
	}
	for _, id := range []combat.WeaponID{combat.PebbleLauncher, combat.OrbitingShells, combat.RiverPulse} {
		lines = append(lines, fmt.Sprintf("%s: %.0f damage", weaponName(id), s.DamageByWeapon[id]))
	}
	for i, line := range lines {
		drawCenteredText(line, int32(155+i*38), 20, uiText)
	}
	drawMenu(finishButtons(), f.selected)
	drawMenuHelp()
}

func finishButtons() []menuButton {
	return []menuButton{
		{"Restart", rl.NewRectangle(screenWidth/2-250, 440, 230, 56)},
		{"Main Menu", rl.NewRectangle(screenWidth/2+20, 440, 230, 56)},
	}
}
