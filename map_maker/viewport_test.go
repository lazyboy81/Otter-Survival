package map_maker

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestVisibleTileEdges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target rl.Vector2
		want   TileRange
	}{
		{"top-left", rl.Vector2{X: 128, Y: 96}, TileRange{0, 0, 16, 12}},
		{"bottom-right", rl.Vector2{X: 896, Y: 672}, TileRange{48, 36, 64, 48}},
		{"interior", rl.Vector2{X: 500, Y: 400}, TileRange{23, 19, 40, 31}},
		{"outside-before", rl.Vector2{X: -1000, Y: -1000}, TileRange{}},
		{"outside-after", rl.Vector2{X: 3000, Y: 3000}, TileRange{64, 48, 64, 48}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			camera := rl.NewCamera2D(rl.Vector2{X: 512, Y: 384}, tc.target, 0, 4)
			if got := VisibleTiles(1024, 768, 64, 48, camera); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	if got := VisibleTiles(1024, 768, 64, 48, rl.Camera2D{}); got != (TileRange{}) {
		t.Fatal("invalid zoom must return an empty range")
	}
}

func TestHeadlessCameraMatchesRaylibMath(t *testing.T) {
	// This raylib function is CPU-only; no graphics context or window is created.
	for _, rotation := range []float32{0, 45, 90} {
		camera := rl.NewCamera2D(rl.Vector2{X: 512, Y: 384}, rl.Vector2{X: 500, Y: 400}, rotation, 4)
		view := ViewBounds(1024, 768, camera)
		for _, screen := range []rl.Vector2{{}, {X: 1024}, {Y: 768}, {X: 1024, Y: 768}} {
			point := rl.GetScreenToWorld2D(screen, camera)
			if point.X < view.X-0.001 || point.Y < view.Y-0.001 || point.X > view.Right()+0.001 || point.Y > view.Bottom()+0.001 {
				t.Fatalf("rotation %g: raylib corner %+v is outside computed view %+v", rotation, point, view)
			}
		}
		if rotation == 0 && (math.Abs(float64(view.Width)-256) > 0.001 || math.Abs(float64(view.Height)-192) > 0.001) {
			t.Fatal("unexpected unrotated view size")
		}
	}
}

func TestMapAuditsDetectRuntimeChanges(t *testing.T) {
	t.Chdir("..")
	world, err := ReadMap(DefaultMapPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := world.AuditSource(DefaultMapPath); err != nil {
		t.Fatal(err)
	}
	world.Collision.Solids[0].X++
	if err := world.AuditSource(DefaultMapPath); err == nil {
		t.Fatal("moving a collider must fail source comparison")
	}
	if err := world.ValidateAtlas(1, 1); err == nil {
		t.Fatal("a too-small atlas must fail")
	}
	path := filepath.Join(t.TempDir(), "invalid.tmj")
	for _, data := range []string{
		`{}`, `{"width":1,"height":1,"tilewidth":16,"tileheight":16,"orientation":"orthogonal"}`,
		`{"width":1,"height":1,"tilewidth":16,"tileheight":16,"orientation":"orthogonal","layers":[{"type":"tilelayer","data":[]}]}`,
		`{"width":1,"height":1,"tilewidth":16,"tileheight":16,"orientation":"orthogonal","layers":[{"type":"tilelayer","data":[2147483649]}]}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadMap(path); err == nil {
			t.Fatalf("invalid map accepted: %s", data)
		}
	}
}
