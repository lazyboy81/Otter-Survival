// Package spawning owns bounded placement and timing, independent of rendering.
package spawning

import (
	"fmt"
	"math"
	"math/rand"
	"otter-survival/collision"
	"otter-survival/entity"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Config struct {
	Interval, Margin, Band float32
	MaxActive, Attempts    int
}

func DefaultConfig() Config {
	return Config{Interval: 1, Margin: 24, Band: 96, MaxActive: 120, Attempts: 32}
}

type Spawner struct {
	config                         Config
	rng                            *rand.Rand
	elapsed                        float32
	Spawned, AttemptsMade, Skipped uint64
}

func New(config Config, rng *rand.Rand) (*Spawner, error) {
	if rng == nil || !valid(config) {
		return nil, fmt.Errorf("invalid spawner configuration or RNG")
	}
	return &Spawner{config: config, rng: rng}, nil
}

func valid(c Config) bool {
	for _, value := range []float32{c.Interval, c.Margin, c.Band} {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return false
		}
	}
	return c.Interval > 0 && c.Margin >= 0 && c.Band >= 24 && c.MaxActive > 0 && c.Attempts > 0 && c.Attempts <= 10000
}

func (s *Spawner) Config() Config { return s.config }

func (s *Spawner) Configure(config Config) error {
	if !valid(config) {
		return fmt.Errorf("invalid spawner configuration")
	}
	// Retain fractional progress when the rate changes, not a backlog of old spawns.
	s.elapsed = min(s.elapsed/s.config.Interval, 1) * config.Interval
	s.config = config
	return nil
}

// Update bounds both placement attempts and catch-up work. Missed intervals from
// a long frame are discarded after four events rather than creating a spawn storm.
func (s *Spawner) Update(dt float32, kind entity.EnemyType, view collision.Rect, world collision.World, manager *entity.EnemyManager) {
	s.update(dt, func() entity.EnemyType { return kind }, view, world, manager)
}

func (s *Spawner) update(dt float32, selectKind func() entity.EnemyType, view collision.Rect, world collision.World, manager *entity.EnemyManager) {
	if dt <= 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return
	}
	s.elapsed = min(s.elapsed+dt, s.config.Interval*4)
	for events := 0; events < 4 && s.elapsed >= s.config.Interval; events++ {
		s.elapsed -= s.config.Interval
		s.TrySpawn(selectKind(), view, world, manager)
	}
}

func (s *Spawner) TrySpawn(kind entity.EnemyType, view collision.Rect, world collision.World, manager *entity.EnemyManager) *entity.Enemy {
	if manager.Len() >= s.config.MaxActive || !view.Valid() {
		s.Skipped++
		return nil
	}
	if _, ok := entity.EnemyDefinitionFor(kind); !ok {
		s.Skipped++
		return nil
	}
	protected := collision.Rect{X: view.X - s.config.Margin, Y: view.Y - s.config.Margin, Width: view.Width + 2*s.config.Margin, Height: view.Height + 2*s.config.Margin}
	for attempt := 0; attempt < s.config.Attempts; attempt++ {
		s.AttemptsMade++
		spanX, spanY := protected.Width+2*s.config.Band-24, protected.Height+2*s.config.Band-24
		x := protected.X - s.config.Band + s.rng.Float32()*spanX
		y := protected.Y - s.config.Band + s.rng.Float32()*spanY
		switch s.rng.Intn(4) {
		case 0:
			y = protected.Y - 24 - s.rng.Float32()*(s.config.Band-24)
		case 1:
			x = protected.Right() + s.rng.Float32()*(s.config.Band-24)
		case 2:
			y = protected.Bottom() + s.rng.Float32()*(s.config.Band-24)
		case 3:
			x = protected.X - 24 - s.rng.Float32()*(s.config.Band-24)
		}
		candidate := collision.Rect{X: x, Y: y, Width: 24, Height: 24}
		if candidate.Overlaps(protected) {
			continue
		}
		blocked := false
		for _, other := range manager.Enemies() {
			if other.Alive() && candidate.Overlaps(other.SpriteBounds()) {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		if enemy, err := manager.Spawn(kind, rl.Vector2{X: x, Y: y}, world); err == nil {
			s.Spawned++
			return enemy
		}
	}
	s.Skipped++
	return nil
}
