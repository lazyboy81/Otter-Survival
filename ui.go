package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	uiBackground = rl.Color{R: 30, G: 25, B: 44, A: 255}
	uiPanel      = rl.Color{R: 51, G: 42, B: 67, A: 255}
	uiAccent     = rl.Color{R: 115, G: 204, B: 184, A: 255}
	uiText       = rl.Color{R: 248, G: 226, B: 197, A: 255}
	uiMuted      = rl.Color{R: 177, G: 164, B: 191, A: 255}
)

type menuButton struct {
	label  string
	bounds rl.Rectangle
}

func screenButtons(labels ...string) []menuButton {
	buttons := make([]menuButton, len(labels))
	for i, label := range labels {
		buttons[i] = menuButton{label, rl.NewRectangle(screenWidth/2-160, float32(310+i*76), 320, 56)}
	}
	return buttons
}

// updateMenu handles input only. Drawing never activates buttons or transitions.
// Hover changes focus only when the mouse moves, so it cannot steal keyboard focus.
func updateMenu(selected *int, buttons []menuButton) int {
	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
		*selected = (*selected + len(buttons) - 1) % len(buttons)
	}
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) || rl.IsKeyPressed(rl.KeyTab) {
		*selected = (*selected + 1) % len(buttons)
	}
	clicked := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	delta := rl.GetMouseDelta()
	for i, button := range buttons {
		if rl.CheckCollisionPointRec(rl.GetMousePosition(), button.bounds) {
			if delta.X != 0 || delta.Y != 0 || clicked {
				*selected = i
			}
			if clicked {
				return i
			}
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		return *selected
	}
	return -1
}

func drawScreenFrame(title, subtitle string) {
	rl.ClearBackground(uiBackground)
	rl.DrawRectangle(screenWidth/2-280, 120, 560, 470, uiPanel)
	rl.DrawRectangle(screenWidth/2-280, 120, 560, 4, uiAccent)
	drawCenteredText(title, 170, 40, uiText)
	drawCenteredText(subtitle, 236, 20, uiMuted)
}

func drawCenteredText(text string, y, size int32, color rl.Color) {
	rl.DrawText(text, (screenWidth-rl.MeasureText(text, size))/2, y, size, color)
}

func drawMenu(buttons []menuButton, selected int) {
	for i, button := range buttons {
		drawButton(button, selected == i)
	}
}

func drawButton(button menuButton, selected bool) {
	fill, text := uiBackground, uiText
	if selected {
		fill, text = uiAccent, uiBackground
	}
	rl.DrawRectangleRec(button.bounds, fill)
	rl.DrawRectangleLinesEx(button.bounds, 2, uiAccent)
	x := int32(button.bounds.X) + (int32(button.bounds.Width)-rl.MeasureText(button.label, 24))/2
	y := int32(button.bounds.Y) + (int32(button.bounds.Height)-24)/2
	rl.DrawText(button.label, x, y, 24, text)
}

func drawMenuHelp() {
	drawCenteredText("Arrow keys / W-S / Tab: select    Enter / Space: confirm", screenHeight-100, 20, uiMuted)
	drawCenteredText("Mouse navigation is also supported", screenHeight-68, 20, uiMuted)
}

func formatDuration(elapsed float32) string {
	seconds := int(elapsed)
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}
