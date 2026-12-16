package entity

import rl "github.com/gen2brain/raylib-go/raylib"

type animation struct {
	elapsed float32
	frame   int
}

func (a *animation) update(dt float32, moving bool) float32 {
	if !moving {
		a.elapsed, a.frame = 0, 0
	} else {
		a.elapsed += max(0, dt)
		period := float32(1.0 / playerFramesShownInSecond)
		steps := int(a.elapsed / period)
		a.frame = (a.frame + steps) % (playerFrameCount + 1)
		a.elapsed -= float32(steps) * period
	}
	return float32(a.frame * playerSize)
}

func facingFrame(frame rl.Rectangle, facing direction) rl.Rectangle {
	if facing == left {
		frame.Width = -frame.Width
	}
	return frame
}
