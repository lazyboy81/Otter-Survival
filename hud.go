package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/combat"
)

type weaponStatus struct {
	Name       string
	Level      int
	Ready      float32
	Continuous bool
}
type hudData struct {
	HP, MaxHP, Elapsed float32
	XP, NextXP         float64
	Level, Kills       int
	Weapons            []weaponStatus
	Boss               bool
	BossHP, BossMax    float32
	BossState          string
}

func (r *Run) hud() hudData {
	data := hudData{HP: r.player.Health.Current(), MaxHP: r.player.Health.Max(), Elapsed: r.elapsed, XP: r.progress.XP, NextXP: r.progress.Threshold(), Level: r.progress.Level, Kills: r.kills}
	for _, slot := range r.weapons.Slots() {
		data.Weapons = append(data.Weapons, weaponStatus{Name: weaponName(slot.ID), Level: slot.Level, Ready: 1 - progressFraction(slot.Remaining, slot.Config.Cooldown), Continuous: slot.ID == combat.OrbitingShells})
	}
	if r.boss != nil && r.boss.Alive() {
		data.Boss = true
		data.BossHP = r.boss.Health.Current()
		data.BossMax = r.boss.Health.Max()
		if r.bossBrain != nil {
			data.BossState = r.bossBrain.State.String()
		}
	}
	return data
}
func (g *Game) drawHUD() {
	data := g.run.hud()
	drawPanel(rl.NewRectangle(20, 20, 280, 86))
	rl.DrawText(fmt.Sprintf("OTTER  /  LEVEL %d", data.Level), 32, 30, 20, uiText)
	drawProgress(rl.NewRectangle(32, 61, 256, 30), data.HP, data.MaxHP, rl.Maroon, fmt.Sprintf("HP %.0f / %.0f", data.HP, data.MaxHP))
	drawPanel(rl.NewRectangle(530, 20, 220, 72))
	rl.DrawText(formatDuration(data.Elapsed), 548, 28, 30, uiText)
	rl.DrawText(fmt.Sprintf("%d DEFEATED", data.Kills), 548, 65, 16, uiAccent)
	if data.Boss {
		drawPanel(rl.NewRectangle(370, 108, 540, 65))
		rl.DrawText("RUINS GUARDIAN / "+data.BossState, 382, 115, 20, rl.Gold)
		drawProgress(rl.NewRectangle(382, 143, 516, 20), data.BossHP, data.BossMax, rl.Maroon, fmt.Sprintf("%.0f / %.0f", data.BossHP, data.BossMax))
	}
	for i, weapon := range data.Weapons {
		x := float32(20 + i*250)
		drawPanel(rl.NewRectangle(x, 578, 238, 58))
		rl.DrawText(fmt.Sprintf("%s Lv.%d", weapon.Name, weapon.Level), int32(x+10), 587, 18, uiText)
		label := ""
		if weapon.Continuous {
			label = "ORBITING"
		}
		drawProgress(rl.NewRectangle(x+10, 612, 218, 14), weapon.Ready, 1, uiAccent, "")
		if label != "" {
			rl.DrawText(label, int32(x+145), 614, 10, uiBackground)
		}
	}
	drawPanel(rl.NewRectangle(20, 648, screenWidth-40, 38))
	drawProgress(rl.NewRectangle(28, 654, screenWidth-56, 26), float32(data.XP), float32(data.NextXP), rl.Color{R: 48, G: 122, B: 111, A: 255}, fmt.Sprintf("Lv.%d  XP %.0f / %.0f", data.Level, data.XP, data.NextXP))
}
