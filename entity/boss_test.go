package entity

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/collision"
	"testing"
)

func TestBossCycleLocksDirectionAndDetectsDeathOnce(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	player := NewPlayer(400, 200, Otter)
	actor, _ := NewBoss(100, 100, player)
	brain := NewBossController(actor)
	brain.Update(3, world)
	if brain.State != BossTelegraph {
		t.Fatal("pursuit must enter telegraph")
	}
	direction := brain.Direction
	player.Position.Y += 100
	brain.Update(0.5, world)
	if brain.Direction != direction || brain.State != BossTelegraph {
		t.Fatal("telegraph must lock charge aim")
	}
	brain.Update(0.35, world)
	if brain.State != BossCharge {
		t.Fatal("telegraph did not enter charge")
	}
	brain.Update(0.65, world)
	if brain.State != BossRecovery {
		t.Fatal("charge duration did not terminate")
	}
	brain.Update(1.2, world)
	if brain.State != BossPursuit {
		t.Fatal("recovery must repeat cycle")
	}
	actor.Health.Kill()
	if !brain.ObserveDeath() || brain.ObserveDeath() || brain.State != BossDead {
		t.Fatal("boss death must be observed once")
	}
}

func TestBossSweptChargeWallAndPlayer(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	player := NewPlayer(250, 121, Otter)
	actor, _ := NewBoss(100, 100, player)
	actor.ID = 1
	brain := NewBossController(actor)
	brain.State = BossCharge
	brain.Remaining = 1
	brain.Direction = rl.Vector2{X: 1}
	brain.Config.ChargeSpeed = 200
	brain.Update(1, world)
	if brain.ApplyChargeContact().Amount != 30 || player.Health.Current() != 70 || brain.ApplyChargeContact().Amount != 0 {
		t.Fatal("swept charge must detect crossing player once")
	}
	actor.Position = rl.Vector2{X: 100, Y: 100}
	brain.State = BossCharge
	brain.Remaining = 1
	world.Solids = []collision.Rect{{X: 180, Width: 2, Height: 1000}}
	brain.Update(1, world)
	if brain.State != BossRecovery || actor.CollisionBounds().Right() > 180 || !world.CanPlace(actor.SpriteBounds(), actor.Collider) {
		t.Fatal("charge must stop on thin wall")
	}
}
