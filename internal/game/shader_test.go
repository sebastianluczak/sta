package game

import (
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestNewCarShader(t *testing.T) {
	t.Parallel()

	if _, err := newCarShader(); err != nil {
		t.Fatal(err)
	}
}

func TestCarLampUniform(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	head := city.Poles[0].Head
	cases := []struct {
		name   string
		car    drive.Car
		wantXY [2]float64
	}{
		{
			name:   "lamp dead ahead of a car facing east",
			car:    drive.Car{X: float64(head.X) - 10, Y: float64(head.Y)},
			wantXY: [2]float64{10, 0},
		},
		{
			name:   "lamp dead ahead of a car facing south",
			car:    drive.Car{X: float64(head.X), Y: float64(head.Y) - 10, Angle: math.Pi / 2},
			wantXY: [2]float64{10, 0},
		},
		{
			name:   "lamp on the right of a car facing east",
			car:    drive.Car{X: float64(head.X), Y: float64(head.Y) - 10},
			wantXY: [2]float64{0, 10},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lamps := carLampUniform(city, tt.car)
			if len(lamps) != 4*carLampSlots {
				t.Fatalf("expected %d floats, got %d", 4*carLampSlots, len(lamps))
			}
			gotX, gotY := float64(lamps[0]), float64(lamps[1])
			if math.Abs(gotX-tt.wantXY[0]) > 1e-4 || math.Abs(gotY-tt.wantXY[1]) > 1e-4 || lamps[2] != poleReach || lamps[3] != 1 {
				t.Fatalf("first lamp = %v, want position %v, reach %d, brightness 1", lamps[:4], tt.wantXY, poleReach)
			}
		})
	}

	for i, value := range carLampUniform(city, drive.Car{X: -1000, Y: -1000}) {
		if value != 0 {
			t.Fatalf("slot value %d should be zero with no lamp in reach, got %v", i, value)
		}
	}
}
