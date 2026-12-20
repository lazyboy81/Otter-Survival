package progression

import "math"

type Curve struct {
	Level, Pending int
	XP, Total      float64
	base, growth   float64
}

func NewCurve(base, growth float64) Curve {
	if base <= 0 || growth < 0 || math.IsNaN(base) || math.IsNaN(growth) || math.IsInf(base, 0) || math.IsInf(growth, 0) {
		base, growth = 5, 3
	}
	return Curve{Level: 1, base: base, growth: growth}
}
func (c Curve) Threshold() float64 { return c.base + c.growth*float64(c.Level-1) }
func (c *Curve) Add(amount float64) int {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0
	}
	c.XP += amount
	c.Total += amount
	earned := 0
	for c.XP+1e-9 >= c.Threshold() {
		c.XP = max(0, c.XP-c.Threshold())
		c.Level++
		c.Pending++
		earned++
	}
	return earned
}
func (c *Curve) Resolve() bool {
	if c.Pending <= 0 {
		return false
	}
	c.Pending--
	return true
}
