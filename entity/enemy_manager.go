package entity

import (
	"fmt"
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type EnemyID uint64

// EnemyManager belongs to one run. Spawning policy remains with the caller.
type EnemyManager struct {
	player  *Player
	enemies []*Enemy
	nextID  EnemyID
}

func NewEnemyManager(player *Player) *EnemyManager {
	return &EnemyManager{player: player}
}

func (m *EnemyManager) Spawn(kind EnemyType, position rl.Vector2, world collision.World) (*Enemy, error) {
	enemy, err := NewEnemy(position.X, position.Y, kind, m.player)
	if err != nil {
		return nil, err
	}
	if !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
		return nil, fmt.Errorf("cannot spawn %s at (%g, %g): outside map or inside solid", kind, position.X, position.Y)
	}
	m.nextID++
	enemy.ID = m.nextID
	m.enemies = append(m.enemies, enemy)
	return enemy, nil
}

func (m *EnemyManager) Update(dt float32, world collision.World) {
	neighbors := make([]neighbor, 0, len(m.enemies))
	for _, enemy := range m.enemies {
		if enemy.Alive() {
			neighbors = append(neighbors, neighbor{id: enemy.ID, body: enemy.CombatBounds()})
		}
	}
	for _, enemy := range m.enemies {
		if !enemy.IsBoss {
			enemy.updateWithNeighbors(dt, world, neighbors)
		}
	}
}

// RemoveDead compacts in place while preserving survivor order. Clearing the
// unused tail releases dead references instead of retaining them in the backing array.
func (m *EnemyManager) RemoveDead() int {
	kept := m.enemies[:0]
	for _, enemy := range m.enemies {
		if enemy.Alive() {
			kept = append(kept, enemy)
		}
	}
	removed := len(m.enemies) - len(kept)
	clear(m.enemies[len(kept):])
	m.enemies = kept
	return removed
}

func (m *EnemyManager) Len() int { return len(m.enemies) }

// Enemies returns a view for queries/rendering. Do not append, reorder or replace
// its entries; the manager owns membership, and removal invalidates the view.
func (m *EnemyManager) Enemies() []*Enemy { return m.enemies }
