package weapons

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"otter-survival/collision"
	"otter-survival/combat"
	"otter-survival/entity"
	"sort"
)

type HitEvent struct {
	Target   entity.EnemyID
	Position rl.Vector2
	XP       int
	Hit      combat.Hit
}

type Projectile struct {
	Position, Direction                               rl.Vector2
	Speed, Radius, Damage, DistanceLeft, LifetimeLeft float32
	HitsLeft                                          int
	hit                                               map[entity.EnemyID]bool
}

type Projectiles struct{ items []*Projectile }

func (p *Projectiles) Items() []*Projectile { return p.items }

func (p *Projectiles) Spawn(attack Attack) {
	if attack.Weapon != combat.PebbleLauncher || attack.Speed <= 0 || attack.Range <= 0 {
		return
	}
	direction := attack.Direction.Normalize()
	if direction.X == 0 && direction.Y == 0 {
		return
	}
	p.items = append(p.items, &Projectile{Position: attack.Origin, Direction: direction, Speed: attack.Speed, Radius: 2, Damage: attack.Damage, DistanceLeft: attack.Range, LifetimeLeft: attack.Range/attack.Speed + 0.05, HitsLeft: 1 + max(0, attack.Pierce), hit: make(map[entity.EnemyID]bool)})
}

func damageEnemy(enemy *entity.Enemy, weapon combat.WeaponID, damage float32) HitEvent {
	body := enemy.CombatBounds()
	hit := enemy.Health.Damage(combat.Attack{Base: damage, Multiplier: 1, Source: combat.Source{Weapon: weapon}})
	return HitEvent{Target: enemy.ID, Position: rl.Vector2{X: body.X, Y: body.Y}, XP: enemy.Stats.XP, Hit: hit}
}

func (system *Projectiles) Update(dt float32, world collision.World, enemies []*entity.Enemy) []HitEvent {
	if dt < 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return nil
	}
	var events []HitEvent
	kept := system.items[:0]
	for _, projectile := range system.items {
		p := projectile
		distance := min(p.Speed*dt, p.DistanceLeft, p.Speed*p.LifetimeLeft)
		end := p.Position.Add(p.Direction.Scale(distance))
		wall := float32(math.Inf(1))
		bounds := world.Bounds
		if p.Position.X < bounds.X+p.Radius || p.Position.Y < bounds.Y+p.Radius || p.Position.X > bounds.Right()-p.Radius || p.Position.Y > bounds.Bottom()-p.Radius {
			continue
		}
		if _, exit, ok := combat.SegmentBox(p.Position.X, p.Position.Y, end.X, end.Y, bounds.X+p.Radius, bounds.Y+p.Radius, bounds.Right()-p.Radius, bounds.Bottom()-p.Radius); ok && exit < 1 {
			wall = exit
		}
		for _, solid := range world.Solids {
			if enter, _, ok := combat.SegmentBox(p.Position.X, p.Position.Y, end.X, end.Y, solid.X-p.Radius, solid.Y-p.Radius, solid.Right()+p.Radius, solid.Bottom()+p.Radius); ok {
				wall = min(wall, enter)
			}
		}
		type candidate struct {
			enemy *entity.Enemy
			time  float32
		}
		var hits []candidate
		for _, enemy := range enemies {
			if !enemy.Alive() || p.hit[enemy.ID] {
				continue
			}
			body := enemy.CombatBounds()
			body.Radius += p.Radius
			if time, ok := combat.SegmentCircle(p.Position.X, p.Position.Y, end.X, end.Y, body); ok && time < wall {
				hits = append(hits, candidate{enemy, time})
			}
		}
		sort.SliceStable(hits, func(i, j int) bool {
			if hits[i].time == hits[j].time {
				return hits[i].enemy.ID < hits[j].enemy.ID
			}
			return hits[i].time < hits[j].time
		})
		for _, hit := range hits {
			if !hit.enemy.Alive() {
				continue
			}
			event := damageEnemy(hit.enemy, combat.PebbleLauncher, p.Damage)
			if event.Hit.Amount > 0 {
				events = append(events, event)
				p.hit[hit.enemy.ID] = true
				p.HitsLeft--
			}
			if p.HitsLeft == 0 {
				break
			}
		}
		p.Position = end
		p.DistanceLeft -= distance
		p.LifetimeLeft -= dt
		if wall <= 1 || p.HitsLeft <= 0 || p.DistanceLeft <= 0 || p.LifetimeLeft <= 0 {
			continue
		}
		kept = append(kept, p)
	}
	clear(system.items[len(kept):])
	system.items = kept
	return events
}
