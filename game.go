package main

import "otter-survival/map_maker"

type GameState uint8

const (
	StateMenu GameState = iota
	StatePlaying
	StateFinish
	StateLevelUp
	StatePaused
	StateVictory
	StateDefeat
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
	pauseSelection   int
	resumeState      GameState
	renderer         *Renderer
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
		((g.state == StatePlaying || g.state == StateLevelUp) && next == StatePaused) ||
		(g.state == StatePaused && next == g.resumeState && ((next == StatePlaying && g.run.progress.Pending == 0) || next == StateLevelUp)) ||
		(g.state == StatePaused && (next == StateFinish || next == StateMenu)) ||
		(g.state == StatePlaying && next == StateDefeat && !g.run.player.Health.Alive()) ||
		(g.state == StatePlaying && next == StateVictory && g.run.won && g.run.player.Health.Alive()) ||
		((g.state == StateFinish || g.state == StateVictory || g.state == StateDefeat) && (next == StatePlaying || next == StateMenu))
	if !allowed {
		return false
	}
	switch next {
	case StatePlaying:
		if g.state == StateLevelUp || g.state == StatePaused {
			break
		}
		run := newRun(g.world)
		if run == nil {
			g.runError = "No clear player spawn found in this map."
			return false
		}
		g.run = run
	case StateFinish, StateVictory, StateDefeat:
		g.finish = finishScreen{duration: g.run.elapsed, stats: g.run.snapshot()}
		g.finish.victory = next == StateVictory
		if !g.run.player.Health.Alive() {
			g.finish.defeated = true
		}
		g.run = nil
	case StateMenu:
		g.menu = menuScreen{}
		g.run = nil
	case StateLevelUp:
		if g.state != StatePaused {
			g.upgradeSelection = 0
		}
		g.run.ensureChoices()
	case StatePaused:
		g.resumeState = g.state
		g.pauseSelection = 0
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
	case StateFinish, StateVictory, StateDefeat:
		g.finish.Update(g)
	case StateLevelUp:
		g.updateLevelUp()
	case StatePaused:
		g.updatePaused()
	}
}

func (g *Game) Draw() {
	switch g.state {
	case StateMenu:
		g.menu.Draw()
	case StatePlaying:
		g.drawPlaying()
	case StateFinish, StateVictory, StateDefeat:
		g.finish.Draw()
	case StateLevelUp:
		g.drawLevelUp()
	case StatePaused:
		g.drawPaused()
	}
	if g.runError != "" {
		drawCenteredText(g.runError, 556, 20, uiAccent)
	}
}
