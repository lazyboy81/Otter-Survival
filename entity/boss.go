package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/collision"
	"otter-survival/combat"
)

type BossState uint8

const (
	BossPursuit BossState = iota
	BossTelegraph
	BossCharge
	BossRecovery
	BossDead
)

func (s BossState) String() string {
	switch s {
	case BossPursuit:
		return "pursuit"
	case BossTelegraph:
		return "telegraph"
	case BossCharge:
		return "charge"
	case BossRecovery:
		return "recovery"
	case BossDead:
		return "dead"
	}
	return "unknown"
}

type BossConfig struct{ PursuitFor, TelegraphFor, ChargeFor, RecoveryFor, ChargeSpeed, ChargeDamage float32 }

func DefaultBossConfig() BossConfig {
	return BossConfig{PursuitFor: 3, TelegraphFor: 0.85, ChargeFor: 0.65, RecoveryFor: 1.2, ChargeSpeed: 150, ChargeDamage: 30}
}

type BossController struct {
	Actor         *Enemy
	State         BossState
	Remaining     float32
	Direction     rl.Vector2
	Config        BossConfig
	chargeContact bool
	deathReported bool
}

func NewBossController(actor *Enemy) *BossController {
	config := DefaultBossConfig()
	return &BossController{Actor: actor, State: BossPursuit, Remaining: config.PursuitFor, Config: config}
}

func (b *BossController) ObserveDeath() bool {
	if b.Actor.Alive() || b.deathReported {
		return false
	}
	b.State = BossDead
	b.deathReported = true
	b.chargeContact = false
	return true
}

func (b *BossController) next() {
	switch b.State {
	case BossPursuit:
		body, target := b.Actor.CombatBounds(), b.Actor.player.CombatBounds()
		b.Direction = rl.Vector2{X: target.X - body.X, Y: target.Y - body.Y}.Normalize()
		if b.Direction.X == 0 && b.Direction.Y == 0 {
			b.Direction.X = 1
		}
		b.State, b.Remaining = BossTelegraph, b.Config.TelegraphFor
	case BossTelegraph:
		b.State, b.Remaining = BossCharge, b.Config.ChargeFor
	case BossCharge:
		b.State, b.Remaining = BossRecovery, b.Config.RecoveryFor
	case BossRecovery:
		b.State, b.Remaining = BossPursuit, b.Config.PursuitFor
	}
}

func (b *BossController) Update(dt float32, world collision.World) {
	b.chargeContact = false
	if b.ObserveDeath() || !b.Actor.Alive() || !b.Actor.player.Health.Alive() || dt <= 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return
	}
	for transitions := 0; transitions < 8 && dt > 0; transitions++ {
		step := min(dt, b.Remaining)
		dt -= step
		b.Remaining -= step
		switch b.State {
		case BossPursuit:
			b.Actor.Update(step, world)
		case BossCharge:
			before := b.Actor.CombatBounds()
			origin := b.Actor.Position
			delta := b.Direction.Scale(b.Config.ChargeSpeed * step)
			b.Actor.Move(delta.X, delta.Y, world)
			after := b.Actor.CombatBounds()
			target := b.Actor.player.CombatBounds()
			target.Radius += before.Radius
			if _, hit := combat.SegmentCircle(before.X, before.Y, after.X, after.Y, target); hit {
				b.chargeContact = true
			}
			b.Actor.Frames.X = b.Actor.animation.update(step, origin != b.Actor.Position)
			if math.Abs(float64(b.Actor.Position.X-origin.X-delta.X)) > 0.01 || math.Abs(float64(b.Actor.Position.Y-origin.Y-delta.Y)) > 0.01 {
				b.Remaining = 0
			}
		default:
			b.Actor.Frames.X = b.Actor.animation.update(step, false)
		}
		if b.Remaining <= 0.000001 {
			b.next()
		} else {
			break
		}
	}
}

// Apply after weapon damage, so a boss killed this frame cannot hurt the player.
func (b *BossController) ApplyChargeContact() combat.Hit {
	if !b.chargeContact || !b.Actor.Alive() {
		return combat.Hit{}
	}
	b.chargeContact = false
	return b.Actor.player.ReceiveAttack(combat.Attack{Base: b.Config.ChargeDamage, Multiplier: 1, Source: combat.Source{EnemyID: uint64(b.Actor.ID)}})
}
