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

	for attempts := 0; attempts < limit*10 && len(result) < limit; attempts++ {
		enemy := entity.NewEnemy(0, 0, entity.EnemyType(rand.Intn(4)*24), player)
		maxX := world.Collision.Bounds.Right() - float32(enemy.Width)
		maxY := world.Collision.Bounds.Bottom() - float32(enemy.Height)
		if maxX < world.Collision.Bounds.X || maxY < world.Collision.Bounds.Y {
			break
		}
		enemy.Position.X = world.Collision.Bounds.X + rand.Float32()*(maxX-world.Collision.Bounds.X)
		enemy.Position.Y = world.Collision.Bounds.Y + rand.Float32()*(maxY-world.Collision.Bounds.Y)
		if world.Collision.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
			result = append(result, enemy)
		}
	}

	return result
}
