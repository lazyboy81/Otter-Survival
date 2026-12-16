package map_maker

import (
	"math/rand"
	"otter-survival/entity"
)

const limit = 100

// GenerateEnemies is the existing prototype helper, not the live spawn system.
// Candidate attempts are bounded and every returned enemy has a valid placement.
func GenerateEnemies(world *WorldMap, player *entity.Player) []*entity.Enemy {
	result := make([]*entity.Enemy, 0, limit)
	manager := entity.NewEnemyManager(player)
	definitions := entity.EnemyDefinitions()

	for attempts := 0; attempts < limit*10 && len(result) < limit; attempts++ {
		kind := definitions[rand.Intn(len(definitions))].Kind
		enemy, err := entity.NewEnemy(0, 0, kind, player)
		if err != nil {
			break
		}
		maxX := world.Collision.Bounds.Right() - float32(enemy.Width)
		maxY := world.Collision.Bounds.Bottom() - float32(enemy.Height)
		if maxX < world.Collision.Bounds.X || maxY < world.Collision.Bounds.Y {
			break
		}
		enemy.Position.X = world.Collision.Bounds.X + rand.Float32()*(maxX-world.Collision.Bounds.X)
		enemy.Position.Y = world.Collision.Bounds.Y + rand.Float32()*(maxY-world.Collision.Bounds.Y)
		if spawned, err := manager.Spawn(kind, enemy.Position, world.Collision); err == nil {
			result = append(result, spawned)
		}
	}

	return result
}
