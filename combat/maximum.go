package combat

// ResizeMaximum grants the increase as current HP, preserving missing HP.
// Decreases clamp current HP. Recomputing unchanged stats never grants healing.
func (h *Health) ResizeMaximum(maximum float32) bool {
	if !finite(maximum) || maximum <= 0 {
		return false
	}
	if h.Alive() {
		h.current = min(maximum, h.current+max(float32(0), maximum-h.maximum))
	}
	h.maximum = maximum
	return true
}
