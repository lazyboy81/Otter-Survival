package collision

import (
	"math/rand"
	"testing"
)

func TestOverlapAndPlacement(t *testing.T) {
	box := Rect{X: 10, Y: 10, Width: 12, Height: 8}
	for _, tc := range []struct {
		name string
		box  Rect
		want bool
	}{
		{"overlap", Rect{X: 21, Y: 17, Width: 2, Height: 2}, true},
		{"right contact", Rect{X: 22, Y: 10, Width: 4, Height: 8}, false},
		{"bottom contact", Rect{X: 10, Y: 18, Width: 12, Height: 4}, false},
		{"separated", Rect{X: 50, Y: 50, Width: 2, Height: 2}, false},
		{"empty", Rect{X: 10, Y: 10}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if box.Overlaps(tc.box) != tc.want || tc.box.Overlaps(box) != tc.want {
				t.Fatalf("overlap should be symmetric and equal %v", tc.want)
			}
		})
	}

	world := World{Bounds: Rect{Width: 100, Height: 100}, Solids: []Rect{{X: 30, Y: 10, Width: 10, Height: 10}}}
	hitbox := Rect{X: 6, Y: 16, Width: 12, Height: 8}
	if !world.CanPlace(Rect{X: 25, Y: 0, Width: 24, Height: 24}, Rect{X: 6, Y: 20, Width: 12, Height: 4}) {
		t.Fatal("sprite-only overlap must be allowed")
	}
	if world.CanPlace(Rect{X: 25, Y: 0, Width: 24, Height: 24}, hitbox) {
		t.Fatal("foot-box overlap must reject a spawn")
	}
	if world.CanPlace(Rect{X: -1, Width: 24, Height: 24}, hitbox) {
		t.Fatal("the full sprite must remain inside map bounds")
	}
	if world.CanPlace(Rect{Width: 24, Height: 24}, Rect{X: 20, Width: 12, Height: 8}) {
		t.Fatal("a local hitbox must fit inside the sprite")
	}
}

func TestMovement(t *testing.T) {
	fullBody := Rect{Width: 10, Height: 10}
	for _, tc := range []struct {
		name         string
		start, solid Rect
		dx, dy, x, y float32
	}{
		{"right thin wall", Rect{X: 10, Y: 20, Width: 10, Height: 10}, Rect{X: 40, Y: 0, Width: 1, Height: 100}, 500, 0, 30, 20},
		{"left thin wall", Rect{X: 70, Y: 20, Width: 10, Height: 10}, Rect{X: 40, Y: 0, Width: 1, Height: 100}, -500, 0, 41, 20},
		{"down thin wall", Rect{X: 20, Y: 10, Width: 10, Height: 10}, Rect{X: 0, Y: 40, Width: 100, Height: 1}, 0, 500, 20, 30},
		{"up thin wall", Rect{X: 20, Y: 70, Width: 10, Height: 10}, Rect{X: 0, Y: 40, Width: 100, Height: 1}, 0, -500, 20, 41},
		{"slide", Rect{X: 30, Y: 10, Width: 10, Height: 10}, Rect{X: 40, Y: 0, Width: 10, Height: 100}, 10, 15, 30, 25},
		{"move away", Rect{X: 30, Y: 10, Width: 10, Height: 10}, Rect{X: 40, Y: 0, Width: 10, Height: 100}, -10, 0, 20, 10},
		{"pass above", Rect{X: 10, Y: 0, Width: 10, Height: 10}, Rect{X: 40, Y: 10, Width: 10, Height: 50}, 60, 0, 70, 0},
		{"top-left bounds", Rect{X: 10, Y: 10, Width: 10, Height: 10}, Rect{}, -500, -500, 0, 0},
		{"bottom-right bounds", Rect{X: 10, Y: 10, Width: 10, Height: 10}, Rect{}, 500, 500, 90, 90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := World{Bounds: Rect{Width: 100, Height: 100}, Solids: []Rect{tc.solid}}
			got := world.Move(tc.start, fullBody, tc.dx, tc.dy)
			if got.X != tc.x || got.Y != tc.y || !world.CanPlace(got, fullBody) {
				t.Fatalf("got %+v, want valid position (%v, %v)", got, tc.x, tc.y)
			}
		})
	}
}

func TestNearestWallAndCorner(t *testing.T) {
	world := World{
		Bounds: Rect{Width: 100, Height: 100},
		Solids: []Rect{
			{X: 70, Width: 10, Height: 100},
			{X: 40, Width: 10, Height: 100},
			{Y: 40, Width: 100, Height: 10},
		},
	}
	sprite := Rect{X: 10, Y: 10, Width: 24, Height: 24}
	hitbox := Rect{X: 6, Y: 16, Width: 12, Height: 8}
	got := world.Move(sprite, hitbox, 500, 500)
	if got.X != 22 || got.Y != 16 || !world.CanPlace(got, hitbox) {
		t.Fatalf("foot box must stop at nearest walls: %+v", got)
	}
	for range 100 {
		if next := world.Move(got, hitbox, 1, 1); next != got {
			t.Fatalf("pushing into a corner must not cause jitter: %+v", next)
		}
	}
	world.Solids[0], world.Solids[1] = world.Solids[1], world.Solids[0]
	if world.Move(sprite, hitbox, 500, 500) != got {
		t.Fatal("solid order must not affect movement")
	}
	invalid := Rect{X: 40, Y: 10, Width: 24, Height: 24}
	if world.Move(invalid, hitbox, 20, 0) != invalid {
		t.Fatal("an invalid start must not be teleported through a wall")
	}
}

func TestMovementAlwaysProducesValidPlacements(t *testing.T) {
	world := World{
		Bounds: Rect{Width: 200, Height: 200},
		Solids: []Rect{
			{X: 40.1, Y: 40.3, Width: 1.7, Height: 90.2},
			{X: 40.1, Y: 130.5, Width: 100.2, Height: 1.3},
			{X: 120.6, Y: 50.7, Width: 30.2, Height: 20.8},
		},
	}
	hitbox := Rect{X: 6, Y: 16, Width: 12, Height: 8}
	rng := rand.New(rand.NewSource(164))
	for i := 0; i < 2000; i++ {
		start := Rect{X: rng.Float32() * 176, Y: rng.Float32() * 176, Width: 24, Height: 24}
		if !world.CanPlace(start, hitbox) {
			continue
		}
		dx, dy := rng.Float32()*800-400, rng.Float32()*800-400
		got := world.Move(start, hitbox, dx, dy)
		if !world.CanPlace(got, hitbox) {
			t.Fatalf("movement (%v, %v) from %+v produced an overlap: %+v", dx, dy, start, got)
		}
	}
}
