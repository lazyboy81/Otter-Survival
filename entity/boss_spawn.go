package entity

import (
	"errors"
	"otter-survival/collision"
	"otter-survival/combat"
)

var errBossPlacement = errors.New("boss does not fit at requested position")

// The boss reuses the project's Wolf art, enlarged and tinted in Render.
func NewBoss(x, y float32, player *Player) (*Enemy, error) {
	enemy, err := NewEnemy(x, y, Wolf, player)
	if err != nil {
		return nil, err
	}
	enemy.IsBoss = true
	enemy.Width, enemy.Height = 48, 48
	enemy.Collider = collision.Rect{X: 10, Y: 34, Width: 28, Height: 14}
	enemy.CombatRadius = 16
	enemy.Stats = EnemyStats{MaxHealth: 750, Speed: 22, ContactDamage: 18, XP: 0}
	enemy.Health = combat.NewHealth(enemy.Stats.MaxHealth)
	return enemy, nil
}

func (m *EnemyManager) SpawnBoss(x, y float32, world collision.World) (*Enemy, error) {
	enemy, err := NewBoss(x, y, m.player)
	if err != nil {
		return nil, err
	}
	if !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
		return nil, errBossPlacement
	}
	m.nextID++
	enemy.ID = m.nextID
	m.enemies = append(m.enemies, enemy)
	return enemy, nil
}
