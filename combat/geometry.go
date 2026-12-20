package combat

type Circle struct{ X, Y, Radius float32 }

func (c Circle) Valid() bool { return finite(c.X) && finite(c.Y) && finite(c.Radius) && c.Radius > 0 }

// Touching combat circles count as contact, independently from world foot boxes.
func (c Circle) Overlaps(other Circle) bool {
	if !c.Valid() || !other.Valid() {
		return false
	}
	dx, dy := float64(c.X)-float64(other.X), float64(c.Y)-float64(other.Y)
	radius := float64(c.Radius) + float64(other.Radius)
	return dx*dx+dy*dy <= radius*radius
}
