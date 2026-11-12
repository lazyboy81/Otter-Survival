package map_maker

import (
	"math/rand"
	"otter-survival/entity"
	"otter-survival/util"
)

const limit = 100

func GenerateEnemies(width, height int, player *entity.Player) []*entity.Enemy {
	result := make([]*entity.Enemy, 0, limit)

	for i := 0; i < limit; i++ {
		result = append(result, entity.NewEnemy(util.RandRangeFloat32(-width, 0), util.RandRangeFloat32(-height, 0), entity.EnemyType(rand.Intn(4)*25), player))
	}

	return result
}
