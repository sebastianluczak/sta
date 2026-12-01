package game

import "testing"

func TestStepDebugZoom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		current   float64
		direction float64
		want      float64
	}{
		{"zoom in", 1, 1, debugZoomStep},
		{"zoom out", 1, -1, 1 / debugZoomStep},
		{"no direction", 2, 0, 2},
		{"clamp at max", debugZoomMax, 1, debugZoomMax},
		{"clamp at min", debugZoomMin, -1, debugZoomMin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stepDebugZoom(tt.current, tt.direction); got != tt.want {
				t.Errorf("stepDebugZoom(%v, %v) = %v, want %v", tt.current, tt.direction, got, tt.want)
			}
		})
	}
}

func TestDebugZoomStaysWithinRange(t *testing.T) {
	t.Parallel()

	// Zooming in and out repeatedly never leaves the supported range.
	z := 1.0
	for range 100 {
		z = stepDebugZoom(z, 1)
	}
	if z != debugZoomMax {
		t.Errorf("zoom in pinned at %v, want %v", z, debugZoomMax)
	}
	for range 200 {
		z = stepDebugZoom(z, -1)
	}
	if z != debugZoomMin {
		t.Errorf("zoom out pinned at %v, want %v", z, debugZoomMin)
	}
}
