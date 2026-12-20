package entity

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"otter-survival/collision"
)

func TestEnemyDefinitionsAndSharedPursuit(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	target := NewPlayer(800, 100, Otter)
	for i, want := range []EnemyStats{
		{MaxHealth: 12, Speed: 18, ContactDamage: 6, XP: 1},
		{MaxHealth: 6, Speed: 32, ContactDamage: 4, XP: 1},
		{MaxHealth: 30, Speed: 12, ContactDamage: 10, XP: 3},
		{MaxHealth: 20, Speed: 26, ContactDamage: 8, XP: 2},
	} {
		definition, ok := EnemyDefinitionFor(EnemyType(i))
		if !ok || definition.Stats != want || definition.SpriteRow != i {
			t.Fatalf("unexpected archetype %d: %+v", i, definition)
		}
		kind, ok := ParseEnemyType(definition.Name)
		if !ok || kind != definition.Kind {
			t.Fatal("CLI name must identify the same enemy kind")
		}
		enemy, err := NewEnemy(100, 100, kind, target)
		if err != nil {
			t.Fatal(err)
		}
		if enemy.Kind != kind || enemy.Stats != want || enemy.SourceFrame().Y != float32(i*24) {
			t.Fatalf("enemy did not copy its definition: %+v", enemy)
		}
		enemy.Update(1, world)
		if math.Abs(float64(enemy.Position.X-100-want.Speed)) > 0.0001 || enemy.Position.Y != 100 {
			t.Fatalf("%s did not pursue at its configured speed: %+v", kind, enemy.Position)
		}
		enemy.Stats.Speed = 999
		fresh, _ := NewEnemy(100, 100, kind, target)
		if fresh.Stats != want {
			t.Fatal("instance mutation must not change later spawns")
		}
	}
	definitions := EnemyDefinitions()
	definitions[0].Stats.MaxHealth = 999
	if definition, _ := EnemyDefinitionFor(Larvae); definition.Stats.MaxHealth != 12 {
		t.Fatal("returned definitions must not mutate defaults")
	}
	if _, ok := ParseEnemyType("boss"); ok {
		t.Fatal("unknown names must be rejected")
	}
	if kind, ok := ParseEnemyType(" WOLF "); !ok || kind != Wolf {
		t.Fatal("enemy names should tolerate casing and surrounding spaces")
	}
	if _, err := NewEnemy(0, 0, EnemyType(255), target); err == nil {
		t.Fatal("unknown kinds must be rejected")
	}
	if _, err := NewEnemy(0, 0, Larvae, nil); err == nil {
		t.Fatal("missing targets must be rejected")
	}
}

func TestEnemyManagerLifecycle(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 1000, Height: 1000}}
	manager := NewEnemyManager(NewPlayer(800, 100, Otter))
	var spawned []*Enemy
	for i := 0; i < 6; i++ {
		enemy, err := manager.Spawn(EnemyType(i%4), rl.Vector2{X: 100, Y: 100}, world)
		if err != nil {
			t.Fatal(err)
		}
		if enemy.ID != EnemyID(i+1) {
			t.Fatal("successful spawns must receive distinct sequential IDs")
		}
		spawned = append(spawned, enemy)
	}
	for _, index := range []int{1, 2, 4} {
		if !spawned[index].MarkDead() || spawned[index].MarkDead() {
			t.Fatal("death marking must be idempotent")
		}
	}
	manager.Update(1, world)
	for i, enemy := range spawned {
		moved := enemy.Position.Distance(rl.Vector2{X: 100, Y: 100})
		if (!enemy.Alive() && moved != 0) || (enemy.Alive() && (moved <= 0 || moved > enemy.Stats.Speed+0.001)) {
			t.Fatalf("enemy %d must update once if alive, never if dead: %+v", i, enemy.Position)
		}
	}
	backing := manager.enemies
	if manager.RemoveDead() != 3 || manager.Len() != 3 {
		t.Fatal("all adjacent and separated dead entries must be removed")
	}
	for i, want := range []EnemyID{1, 4, 6} {
		if manager.Enemies()[i].ID != want {
			t.Fatal("survivor order and IDs must remain stable")
		}
	}
	for _, slot := range backing[manager.Len():] {
		if slot != nil {
			t.Fatal("unused backing-array tail must release references")
		}
	}
	if manager.RemoveDead() != 0 {
		t.Fatal("second removal should be harmless")
	}
	for _, enemy := range manager.Enemies() {
		enemy.MarkDead()
	}
	if manager.RemoveDead() != 3 || manager.Len() != 0 {
		t.Fatal("removing every enemy must leave an empty manager")
	}
	enemy, err := manager.Spawn(Wolf, rl.Vector2{X: 100, Y: 100}, world)
	if err != nil || enemy.ID != 7 {
		t.Fatal("IDs must not be reused after clearing a run's enemies")
	}
}

func TestEnemyManagerRejectsInvalidSpawns(t *testing.T) {
	world := collision.World{Bounds: collision.Rect{Width: 100, Height: 100}, Solids: []collision.Rect{{X: 40, Y: 40, Width: 20, Height: 20}}}
	manager := NewEnemyManager(NewPlayer(0, 0, Otter))
	for _, position := range []rl.Vector2{{X: -1}, {X: 90}, {X: 34, Y: 24}, {X: float32(math.NaN())}} {
		if _, err := manager.Spawn(Larvae, position, world); err == nil {
			t.Fatal("invalid placement must fail")
		}
	}
	if _, err := manager.Spawn(EnemyType(255), rl.Vector2{}, world); err == nil {
		t.Fatal("invalid kind must fail")
	}
	if manager.Len() != 0 {
		t.Fatal("failed spawns must not enter the manager")
	}
	enemy, err := manager.Spawn(Larvae, rl.Vector2{}, world)
	if err != nil || enemy.ID != 1 {
		t.Fatal("failed spawns must not consume instance IDs")
	}
	if _, err := NewEnemyManager(nil).Spawn(Larvae, rl.Vector2{}, world); err == nil {
		t.Fatal("missing target must fail")
	}
	var empty EnemyManager
	if empty.RemoveDead() != 0 {
		t.Fatal("removing from an empty manager must be safe")
	}
}
