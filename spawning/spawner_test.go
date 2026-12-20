package spawning

import (
	"math/rand"
	"otter-survival/collision"
	"otter-survival/entity"
	"testing"
)

func TestSeededBoundedSpawning(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1024, Height: 768}, Solids: []collision.Rect{{X: 400, Y: 200, Width: 100, Height: 80}}}
	view := collision.Rect{X: 300, Y: 250, Width: 256, Height: 192}
	var first [][2]float32
	for replay := 0; replay < 2; replay++ {
		manager := entity.NewEnemyManager(entity.NewPlayer(400, 350, entity.Otter))
		config := DefaultConfig()
		config.MaxActive = 12
		spawner, _ := New(config, rand.New(rand.NewSource(167)))
		for range 100 {
			spawner.Update(1, entity.Larvae, view, world, manager)
		}
		if manager.Len() != 12 || spawner.AttemptsMade > 100*uint64(config.Attempts) {
			t.Fatal("cap or attempt bound failed")
		}
		protected := collision.Rect{X: view.X - config.Margin, Y: view.Y - config.Margin, Width: view.Width + 2*config.Margin, Height: view.Height + 2*config.Margin}
		for i, enemy := range manager.Enemies() {
			if !world.CanPlace(enemy.SpriteBounds(), enemy.Collider) || enemy.SpriteBounds().Overlaps(protected) {
				t.Fatal("visible or invalid spawn")
			}
			for _, other := range manager.Enemies()[:i] {
				if enemy.SpriteBounds().Overlaps(other.SpriteBounds()) {
					t.Fatal("overlapping spawn")
				}
			}
			position := [2]float32{enemy.Position.X, enemy.Position.Y}
			if replay == 0 {
				first = append(first, position)
			} else if first[i] != position {
				t.Fatal("same seed must replay identically")
			}
		}
	}
}

func TestSpawnerAtEdgesAndImpossiblePlacement(t *testing.T) {
	for _, view := range []collision.Rect{{Width: 100, Height: 100}, {X: -100, Y: -100, Width: 400, Height: 400}} {
		world := collision.World{Bounds: collision.Rect{Width: 100, Height: 100}}
		manager := entity.NewEnemyManager(entity.NewPlayer(0, 0, entity.Otter))
		spawner, _ := New(DefaultConfig(), rand.New(rand.NewSource(1)))
		spawner.Update(1000, entity.Fly, view, world, manager)
		if manager.Len() != 0 || spawner.AttemptsMade > 4*32 || spawner.Skipped != 4 {
			t.Fatal("impossible edge spawn must stop after bounded work")
		}
	}
	manager := entity.NewEnemyManager(entity.NewPlayer(0, 0, entity.Otter))
	spawner, _ := New(DefaultConfig(), rand.New(rand.NewSource(1)))
	spawner.Update(0, entity.Larvae, collision.Rect{}, collision.World{}, manager)
	if spawner.AttemptsMade != 0 {
		t.Fatal("no elapsed simulation time must not spawn")
	}
	if _, err := New(Config{}, rand.New(rand.NewSource(1))); err == nil {
		t.Fatal("invalid config accepted")
	}
}
