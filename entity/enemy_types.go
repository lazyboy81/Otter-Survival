package entity

import "strings"

// EnemyType identifies a kind of enemy, not a row or pixel coordinate.
type EnemyType uint8

const (
	Larvae EnemyType = iota
	Fly
	Thingy
	Wolf
)

type EnemyStats struct {
	MaxHealth     float32 `json:"max_health"`
	Speed         float32 `json:"speed"`
	ContactDamage float32 `json:"contact_damage"`
	XP            int     `json:"xp"`
}

type EnemyDefinition struct {
	Kind      EnemyType
	Name      string
	SpriteRow int
	Stats     EnemyStats
}

// EnemyDefinitions is the central starting configuration. Each call returns a
// value copy; callers cannot accidentally modify defaults for future runs.
func EnemyDefinitions() [4]EnemyDefinition {
	return [4]EnemyDefinition{
		{Kind: Larvae, Name: "larvae", SpriteRow: 0, Stats: EnemyStats{MaxHealth: 12, Speed: 18, ContactDamage: 6, XP: 1}},
		{Kind: Fly, Name: "fly", SpriteRow: 1, Stats: EnemyStats{MaxHealth: 6, Speed: 32, ContactDamage: 4, XP: 1}},
		{Kind: Thingy, Name: "thingy", SpriteRow: 2, Stats: EnemyStats{MaxHealth: 30, Speed: 12, ContactDamage: 10, XP: 3}},
		{Kind: Wolf, Name: "wolf", SpriteRow: 3, Stats: EnemyStats{MaxHealth: 20, Speed: 26, ContactDamage: 8, XP: 2}},
	}
}

func EnemyDefinitionFor(kind EnemyType) (EnemyDefinition, bool) {
	for _, definition := range EnemyDefinitions() {
		if definition.Kind == kind {
			return definition, true
		}
	}
	return EnemyDefinition{}, false
}

func ParseEnemyType(name string) (EnemyType, bool) {
	for _, definition := range EnemyDefinitions() {
		if definition.Name == strings.ToLower(strings.TrimSpace(name)) {
			return definition.Kind, true
		}
	}
	return 0, false
}

func (kind EnemyType) String() string {
	if definition, ok := EnemyDefinitionFor(kind); ok {
		return definition.Name
	}
	return "unknown"
}
