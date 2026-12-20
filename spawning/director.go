package spawning

import (
	"fmt"
	"math"
	"math/rand"
	"otter-survival/collision"
	"otter-survival/entity"
)

const SurvivalDuration float32 = 8 * 60

type Weight struct {
	Kind  entity.EnemyType
	Value float32
}
type Phase struct {
	Name            string
	Start, Interval float32
	Cap             int
	Weights         []Weight
}

func DefaultPhases() []Phase {
	return []Phase{
		{Name: "Shallows", Start: 0, Interval: 1, Cap: 50, Weights: []Weight{{entity.Larvae, 1}}},
		{Name: "Gathering", Start: 120, Interval: 0.75, Cap: 80, Weights: []Weight{{entity.Larvae, 7}, {entity.Fly, 3}}},
		{Name: "Hunt", Start: 240, Interval: 0.5, Cap: 120, Weights: []Weight{{entity.Larvae, 4}, {entity.Fly, 3}, {entity.Thingy, 2}, {entity.Wolf, 1}}},
		{Name: "Flood", Start: 360, Interval: 0.32, Cap: 160, Weights: []Weight{{entity.Larvae, 2}, {entity.Fly, 3}, {entity.Thingy, 2}, {entity.Wolf, 3}}},
	}
}

type Director struct {
	Spawner    *Spawner
	phases     []Phase
	rng        *rand.Rand
	phaseIndex int
	capLimit   int
}

func NewDirector(phases []Phase, seed int64) (*Director, error) {
	if len(phases) == 0 || phases[0].Start != 0 {
		return nil, fmt.Errorf("spawn phases must begin at zero")
	}
	copyPhases := make([]Phase, len(phases))
	for i, phase := range phases {
		if math.IsNaN(float64(phase.Start)) || math.IsInf(float64(phase.Start), 0) || phase.Start < 0 || phase.Start >= SurvivalDuration || (i > 0 && phase.Start <= phases[i-1].Start) {
			return nil, fmt.Errorf("invalid phase boundary")
		}
		config := DefaultConfig()
		config.Interval, config.MaxActive = phase.Interval, phase.Cap
		if !valid(config) {
			return nil, fmt.Errorf("invalid phase spawn settings")
		}
		total := float32(0)
		for _, weight := range phase.Weights {
			if _, ok := entity.EnemyDefinitionFor(weight.Kind); !ok || weight.Value < 0 || math.IsNaN(float64(weight.Value)) || math.IsInf(float64(weight.Value), 0) {
				return nil, fmt.Errorf("invalid enemy weight")
			}
			total += weight.Value
		}
		if total <= 0 || math.IsInf(float64(total), 0) {
			return nil, fmt.Errorf("empty weighted phase")
		}
		copyPhases[i] = phase
		copyPhases[i].Weights = append([]Weight(nil), phase.Weights...)
	}
	rng := rand.New(rand.NewSource(seed))
	spawner, err := New(DefaultConfig(), rng)
	if err != nil {
		return nil, err
	}
	return &Director{Spawner: spawner, phases: copyPhases, rng: rng, phaseIndex: -1}, nil
}

func (d *Director) PhaseAt(elapsed float32) Phase {
	if elapsed >= SurvivalDuration {
		return Phase{Name: "Boss encounter", Start: SurvivalDuration, Interval: 1.5, Cap: 100, Weights: append([]Weight(nil), d.phases[len(d.phases)-1].Weights...)}
	}
	index := 0
	for i := range d.phases {
		if elapsed >= d.phases[i].Start {
			index = i
		}
	}
	phase := d.phases[index]
	phase.Weights = append([]Weight(nil), phase.Weights...)
	return phase
}

func (d *Director) BossDue(elapsed float32) bool { return elapsed >= SurvivalDuration }
func (d *Director) SetCapLimit(limit int)        { d.capLimit = max(0, limit); d.phaseIndex = -1 }

func (d *Director) choose(phase Phase) entity.EnemyType {
	total := float32(0)
	for _, weight := range phase.Weights {
		total += weight.Value
	}
	roll := d.rng.Float32() * total
	for _, weight := range phase.Weights {
		roll -= weight.Value
		if roll < 0 {
			return weight.Kind
		}
	}
	return phase.Weights[len(phase.Weights)-1].Kind
}

func (d *Director) Update(dt, elapsed float32, view collision.Rect, world collision.World, manager *entity.EnemyManager) {
	if dt <= 0 || math.IsNaN(float64(elapsed)) || math.IsInf(float64(elapsed), 0) {
		return
	}
	phase := d.PhaseAt(elapsed)
	index := int(phase.Start)
	if d.phaseIndex != index {
		config := d.Spawner.Config()
		config.Interval, config.MaxActive = phase.Interval, phase.Cap
		if d.capLimit > 0 {
			config.MaxActive = min(config.MaxActive, d.capLimit)
		}
		if d.Spawner.Configure(config) != nil {
			return
		}
		d.phaseIndex = index
	}
	d.Spawner.update(dt, func() entity.EnemyType { return d.choose(phase) }, view, world, manager)
}
