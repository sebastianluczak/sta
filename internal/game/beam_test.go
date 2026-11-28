package game

import (
	"math"
	"testing"
)

func TestBeamFan(t *testing.T) {
	t.Parallel()

	const height = 96
	fan := beamFan([]float64{100, 100, 100}, math.Pi/6, height)
	if len(fan) != 4 {
		t.Fatalf("expected the car centre plus one vertex per ray, got %d vertices", len(fan))
	}
	if fan[0].DstX != -carWidth/2 || fan[0].DstY != height/2 {
		t.Fatalf("the fan must start at the car centre, got (%v, %v)", fan[0].DstX, fan[0].DstY)
	}
	middle := fan[2]
	if math.Abs(float64(middle.DstX)-(100-carWidth/2)) > 1e-3 || math.Abs(float64(middle.DstY)-height/2) > 1e-3 {
		t.Fatalf("the centre ray should run straight ahead of the car, got (%v, %v)", middle.DstX, middle.DstY)
	}
	if fan[1].DstY >= fan[2].DstY || fan[3].DstY <= fan[2].DstY {
		t.Fatalf("rays must sweep across the beam: %v %v %v", fan[1].DstY, fan[2].DstY, fan[3].DstY)
	}

	short := beamFan([]float64{100, 20, 100}, math.Pi/6, height)
	if short[2].DstX >= middle.DstX {
		t.Fatalf("a blocked ray must end sooner: %v vs %v", short[2].DstX, middle.DstX)
	}
}

func TestFanIndices(t *testing.T) {
	t.Parallel()

	const rays = 5
	indices := fanIndices(rays)
	if len(indices) != 3*(rays-1) {
		t.Fatalf("expected %d triangles, got %d indices", rays-1, len(indices))
	}
	for i := 0; i < len(indices); i += 3 {
		if indices[i] != 0 || indices[i+1] < 1 || indices[i+2] != indices[i+1]+1 || indices[i+2] > rays {
			t.Fatalf("triangle %d is not a fan wedge over %d rays: %v", i/3, rays, indices[i:i+3])
		}
	}
}
