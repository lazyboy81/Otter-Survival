package util

import (
	"math"
	"math/rand/v2"
)

func Clamp(v, min, max float64) int {
	return int(math.Max(min, math.Min(v, max)))
}

func ClampFloat32(v, min, max float64) float32 {
	return float32(math.Max(min, math.Min(v, max)))
}

func RandRangeFloat64(min, max int) float64 {
	return float64(rand.IntN(max-min) + min)
}

func RandRangeFloat32(min, max int) float32 {
	return float32(rand.IntN(max-min) + min)
}

func RandRangeInt(min, max int) int {
	return rand.IntN(max-min) + min
}
