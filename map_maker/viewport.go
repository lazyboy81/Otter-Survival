package map_maker

import (
	"math"
	"otter-survival/collision"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TileRange struct {
	StartCol, StartRow, EndCol, EndRow int
}

// ViewBounds is the CPU-only inverse of Camera2D for the four viewport corners.
// Taking all four corners also gives a conservative draw area for rotated cameras.
func ViewBounds(width, height int, camera rl.Camera2D) collision.Rect {
	if width <= 0 || height <= 0 || camera.Zoom <= 0 {
		return collision.Rect{}
	}
	angle := -float64(camera.Rotation) * math.Pi / 180
	sin, cos := math.Sincos(angle)
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, corner := range [4][2]float64{{0, 0}, {float64(width), 0}, {0, float64(height)}, {float64(width), float64(height)}} {
		x := (corner[0] - float64(camera.Offset.X)) / float64(camera.Zoom)
		y := (corner[1] - float64(camera.Offset.Y)) / float64(camera.Zoom)
		worldX := float64(camera.Target.X) + x*cos - y*sin
		worldY := float64(camera.Target.Y) + x*sin + y*cos
		minX, minY = math.Min(minX, worldX), math.Min(minY, worldY)
		maxX, maxY = math.Max(maxX, worldX), math.Max(maxY, worldY)
	}
	return collision.Rect{X: float32(minX), Y: float32(minY), Width: float32(maxX - minX), Height: float32(maxY - minY)}
}

// VisibleTiles is used by both rendering and headless checks. End bounds are exclusive.
func VisibleTiles(width, height, mapWidth, mapHeight int, camera rl.Camera2D) TileRange {
	view := ViewBounds(width, height, camera)
	if !view.Valid() || mapWidth <= 0 || mapHeight <= 0 {
		return TileRange{}
	}
	clamp := func(value float64, limit int) int { return int(max(0, min(value, float64(limit)))) }
	return TileRange{
		StartCol: clamp(math.Floor(float64(view.X)/rectWidth), mapWidth),
		StartRow: clamp(math.Floor(float64(view.Y)/rectHeight), mapHeight),
		EndCol:   clamp(math.Ceil(float64(view.Right())/rectWidth), mapWidth),
		EndRow:   clamp(math.Ceil(float64(view.Bottom())/rectHeight), mapHeight),
	}
}
