package combat

import "math"

func SegmentCircle(ax, ay, bx, by float32, circle Circle) (float32, bool) {
	if !circle.Valid() {
		return 0, false
	}
	dx, dy := float64(bx)-float64(ax), float64(by)-float64(ay)
	fx, fy := float64(ax)-float64(circle.X), float64(ay)-float64(circle.Y)
	c := fx*fx + fy*fy - float64(circle.Radius)*float64(circle.Radius)
	if c <= 0 {
		return 0, true
	}
	a := dx*dx + dy*dy
	if a == 0 {
		return 0, false
	}
	b := fx*dx + fy*dy
	disc := b*b - a*c
	if disc < 0 {
		return 0, false
	}
	t := (-b - math.Sqrt(disc)) / a
	return float32(t), t >= 0 && t <= 1
}

// SegmentBox returns entry/exit fractions for a segment and an AABB.
func SegmentBox(ax, ay, bx, by, left, top, right, bottom float32) (float32, float32, bool) {
	enter, exit := float32(0), float32(1)
	for _, axis := range [][4]float32{{ax, bx - ax, left, right}, {ay, by - ay, top, bottom}} {
		if axis[1] == 0 {
			if axis[0] < axis[2] || axis[0] > axis[3] {
				return 0, 0, false
			}
			continue
		}
		a, b := (axis[2]-axis[0])/axis[1], (axis[3]-axis[0])/axis[1]
		if a > b {
			a, b = b, a
		}
		enter, exit = max(enter, a), min(exit, b)
		if enter > exit {
			return 0, 0, false
		}
	}
	return enter, exit, true
}
