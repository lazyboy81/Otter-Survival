package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"testing"
)

func TestPresentationAndMouseMapping(t *testing.T) {
	for _, size := range [][2]float32{{1280, 720}, {640, 360}, {1024, 768}, {1920, 1080}, {800, 1000}, {1500, 800}} {
		rect := presentationRect(size[0], size[1])
		if math.Abs(float64(rect.Width/rect.Height-16.0/9)) > 0.00001 {
			t.Fatal("aspect ratio changed")
		}
		for _, button := range append(screenButtons("Play", "Quit"), finishButtons()...) {
			want := rl.Vector2{X: button.bounds.X + button.bounds.Width/2, Y: button.bounds.Y + button.bounds.Height/2}
			native := rl.Vector2{X: rect.X + want.X*rect.Width/screenWidth, Y: rect.Y + want.Y*rect.Height/screenHeight}
			got, ok := windowToUI(native, size[0], size[1])
			if !ok || !rl.CheckCollisionPointRec(got, button.bounds) || got.Distance(want) > 0.001 {
				t.Fatalf("mouse mismatch %v %v %v", size, want, got)
			}
		}
		for _, p := range []rl.Vector2{{X: -1}, {Y: -1}, {X: size[0]}, {Y: size[1]}} {
			if _, ok := windowToUI(p, size[0], size[1]); ok {
				t.Fatal("outside click accepted")
			}
		}
		if rect.X > 0 {
			if _, ok := windowToUI(rl.Vector2{X: rect.X / 2, Y: size[1] / 2}, size[0], size[1]); ok {
				t.Fatal("side bar accepted")
			}
		}
		if rect.Y > 0 {
			if _, ok := windowToUI(rl.Vector2{X: size[0] / 2, Y: rect.Y / 2}, size[0], size[1]); ok {
				t.Fatal("top bar accepted")
			}
		}
	}
	if _, ok := windowToUI(rl.Vector2{}, 0, 0); ok {
		t.Fatal("zero-size accepted")
	}
}
