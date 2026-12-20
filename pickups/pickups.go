package pickups

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"math/rand"
	"otter-survival/entity"
)

type Kind uint8

const (
	XP Kind = iota
	Healing
)

type Config struct {
	MagnetRadius, CollectRadius, Speed, HealChance float32
	HealAmount                                     int
}

func DefaultConfig() Config {
	return Config{MagnetRadius: 32, CollectRadius: 10, Speed: 160, HealChance: 0.02, HealAmount: 20}
}

type Item struct {
	Kind      Kind
	Position  rl.Vector2
	Value     int
	attracted bool
}
type Collected struct {
	XP      int
	Healing float32
	Count   int
}
type System struct {
	Config  Config
	rng     *rand.Rand
	items   []Item
	dropped map[uint64]bool
}

func New(config Config, rng *rand.Rand) *System {
	if rng == nil {
		rng = rand.New(rand.NewSource(177))
	}
	return &System{Config: config, rng: rng, dropped: make(map[uint64]bool)}
}
func (s *System) Items() []Item { return s.items }

func (s *System) Drop(id uint64, position rl.Vector2, xp int) {
	if id == 0 || xp <= 0 || s.dropped[id] {
		return
	}
	s.dropped[id] = true
	s.items = append(s.items, Item{Kind: XP, Position: position, Value: xp})
	if s.rng.Float32() < max(float32(0), min(float32(1), s.Config.HealChance)) && s.Config.HealAmount > 0 {
		s.items = append(s.items, Item{Kind: Healing, Position: position, Value: s.Config.HealAmount})
	}
}

func (s *System) Update(dt float32, player *entity.Player) Collected {
	if !player.Health.Alive() || dt < 0 || math.IsNaN(float64(dt)) || math.IsInf(float64(dt), 0) {
		return Collected{}
	}
	body := player.CombatBounds()
	target := rl.Vector2{X: body.X, Y: body.Y}
	var result Collected
	kept := s.items[:0]
	for _, item := range s.items {
		direction := target.Subtract(item.Position)
		distance := direction.Length()
		if distance <= max(float32(0), s.Config.MagnetRadius) {
			item.attracted = true
		}
		if item.attracted && distance > 0 {
			item.Position = item.Position.Add(direction.Scale(min(max(float32(0), s.Config.Speed)*dt, distance) / distance))
		}
		if item.Position.Distance(target) <= max(float32(0), s.Config.CollectRadius) {
			if item.Kind == XP {
				result.XP += item.Value
			} else {
				result.Healing += player.Health.Heal(float32(item.Value))
			}
			result.Count++
			continue
		}
		kept = append(kept, item)
	}
	clear(s.items[len(kept):])
	s.items = kept
	return result
}
