package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/combat"
	"otter-survival/entity"
)

const maxFeedback = 256

type visualEffect struct {
	position, velocity  rl.Vector2
	remaining, duration float32
	label               string // Empty labels are small death particles.
	color               rl.Color
}
type feedbackSystem struct {
	items   []visualEffect
	flashes map[entity.EnemyID]float32
}

func (f *feedbackSystem) add(item visualEffect) {
	if len(f.items) < maxFeedback {
		f.items = append(f.items, item)
	}
}
func (f *feedbackSystem) text(position rl.Vector2, label string, color rl.Color) {
	position.Y -= 12
	f.add(visualEffect{position: position, velocity: rl.Vector2{Y: -16}, remaining: 0.65, duration: 0.65, label: label, color: color})
}
func (f *feedbackSystem) hit(id entity.EnemyID, position rl.Vector2, amount float32) {
	if f.flashes == nil {
		f.flashes = make(map[entity.EnemyID]float32)
	}
	if len(f.flashes) < maxFeedback || f.flashes[id] > 0 {
		f.flashes[id] = 0.12
	}
	f.text(position, fmt.Sprintf("%.0f", amount), uiText)
}
func (f *feedbackSystem) death(position rl.Vector2) {
	for i := 0; i < 6; i++ {
		angle := float64(i) * math.Pi / 3
		f.add(visualEffect{position: position, velocity: rl.Vector2{X: float32(math.Cos(angle)) * 24, Y: float32(math.Sin(angle)) * 24}, remaining: 0.35, duration: 0.35, color: rl.Gold})
	}
}
func (f *feedbackSystem) update(dt float32) {
	kept := f.items[:0]
	for _, item := range f.items {
		item.remaining -= dt
		if item.remaining > 0 {
			item.position = item.position.Add(item.velocity.Scale(dt))
			kept = append(kept, item)
		}
	}
	clear(f.items[len(kept):])
	f.items = kept
	for id, time := range f.flashes {
		time -= dt
		if time <= 0 {
			delete(f.flashes, id)
		} else {
			f.flashes[id] = time
		}
	}
}
func (f *feedbackSystem) draw() {
	for _, item := range f.items {
		color := item.color
		color.A = uint8(255 * min(float32(1), item.remaining/item.duration))
		if item.label == "" {
			rl.DrawRectangle(int32(item.position.X), int32(item.position.Y), 2, 2, color)
		} else {
			rl.DrawTextEx(rl.GetFontDefault(), item.label, item.position, 8, 1, color)
		}
	}
}
func (r *Run) recordPlayerHit(hit combat.Hit) {
	r.damageTaken += hit.Amount
	if hit.Amount > 0 {
		body := r.player.CombatBounds()
		r.feedback.text(rl.Vector2{X: body.X, Y: body.Y}, fmt.Sprintf("-%.0f HP", hit.Amount), rl.Red)
	}
}
