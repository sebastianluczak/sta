package game

import (
	"image"
	"testing"
)

func TestShadowPolygon(t *testing.T) {
	t.Parallel()

	rect := image.Rect(0, 0, 10, 10)
	cases := []struct {
		name      string
		dx, dy    float64
		wantCount int
	}{
		{name: "no offset is the footprint", wantCount: 4},
		{name: "axis aligned throw stays a rectangle", dx: 6, wantCount: 4},
		{name: "diagonal throw is a hexagon", dx: 4, dy: 6, wantCount: 6},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := len(shadowPolygon(rect, tt.dx, tt.dy)); got != tt.wantCount {
				t.Fatalf("shadowPolygon(dx=%v, dy=%v) has %d corners, want %d", tt.dx, tt.dy, got, tt.wantCount)
			}
		})
	}
}

func TestShadowPolygonCoversFootprintAndTip(t *testing.T) {
	t.Parallel()

	hull := shadowPolygon(image.Rect(0, 0, 10, 10), 4, 6)
	has := func(want point) bool {
		for _, p := range hull {
			if p == want {
				return true
			}
		}
		return false
	}
	// The near corner stays put and the far corner is thrown the whole way.
	if !has(point{0, 0}) || !has(point{14, 16}) {
		t.Fatalf("hull %v should include the footprint's corner (0,0) and the shadow tip (14,16)", hull)
	}
}

func TestConvexHullDropsInteriorPoints(t *testing.T) {
	t.Parallel()

	hull := convexHull([]point{{0, 0}, {4, 0}, {4, 4}, {0, 4}, {2, 2}, {2, 0}})
	if len(hull) != 4 {
		t.Fatalf("hull = %v, want the 4 corners of the square", hull)
	}
}
