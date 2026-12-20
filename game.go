package main

import "otter-survival/map_maker"

type GameState uint8

const (
	StateMenu GameState = iota
	StatePlaying
	StateFinish
	StateLevelUp
)

// Game owns application state. Assets and the static map live across runs.
type Game struct {
	state            GameState
	world            *map_maker.WorldMap
	run              *Run
	menu             menuScreen
	finish           finishScreen
	quit             bool
	runError         string
	upgradeSelection int
}

func newGame(world *map_maker.WorldMap) *Game {
	return &Game{state: StateMenu, world: world}
}

// transition is the only place that changes state or starts/discards a run.
// Illegal transitions leave the current run untouched.
func (g *Game) transition(next GameState) bool {
	allowed := (g.state == StateMenu && next == StatePlaying) ||
		(g.state == StatePlaying && next == StateFinish) ||
		(g.state == StatePlaying && next == StateLevelUp && g.run.progress.Pending > 0) ||
		(g.state == StateLevelUp && next == StatePlaying && g.run.progress.Pending == 0) ||
		(g.state == StateFinish && (next == StatePlaying || next == StateMenu))
	if !allowed {
		return false
	}
	switch next {
	case StatePlaying:
		if g.state == StateLevelUp {
			break
		}
		run := newRun(g.world)
		if run == nil {
			g.runError = "No clear player spawn found in this map."
			return false
		}
		g.run = run
	case StateFinish:
		g.finish = finishScreen{duration: g.run.elapsed}
		if !g.run.player.Health.Alive() {
			g.finish.defeated = true
		}
		g.run = nil
	case StateMenu:
		g.menu = menuScreen{}
	case StateLevelUp:
		g.upgradeSelection = 0
		g.run.ensureChoices()
	}
	g.state = next
	g.runError = ""
	return true
}

func (g *Game) Update(dt float32) {
	switch g.state {
	case StateMenu:
		g.menu.Update(g)
	case StatePlaying:
		g.updatePlaying(dt)
	case StateFinish:
		g.finish.Update(g)
	case StateLevelUp:
		g.updateLevelUp()
	}
}

func (g *Game) Draw() {
	switch g.state {
	case StateMenu:
		g.menu.Draw()
	case StatePlaying:
		g.drawPlaying()
	case StateFinish:
		g.finish.Draw()
	case StateLevelUp:
		g.drawLevelUp()
	}
	if g.runError != "" {
		drawCenteredText(g.runError, 556, 20, uiAccent)
	}
}
