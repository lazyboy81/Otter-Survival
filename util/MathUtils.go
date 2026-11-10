package util

import "math"

func Clamp(v, min, max float64) int {
	return int(math.Max(min, math.Min(v, max)))
}
