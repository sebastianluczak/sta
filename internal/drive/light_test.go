package drive

import (
	"image"
	"math"
	"testing"
)

// wallCity has a single building spanning x 100..120 and y -50..50.
func wallCity() City {
	return City{Blocks: []Block{{Buildings: []image.Rectangle{image.Rect(100, -50, 120, 50)}}}}
}

func TestCity_LightSweep(t *testing.T) {
	t.Parallel()

	const limit = 150
	cases := []struct {
		name    string
		x, y    float64
		heading float64
		want    []float64
	}{
		{name: "centre ray stopped by the wall, outer rays pass its corners", heading: 0, want: []float64{limit, 100, limit}},
		{name: "facing away from the wall", heading: math.Pi, want: []float64{limit, limit, limit}},
		{name: "starting inside the wall", x: 110, heading: 0, want: []float64{0, 0, 0}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := wallCity().LightSweep(tt.x, tt.y, tt.heading, math.Pi/6, limit, 3)
			for i := range tt.want {
				if math.Abs(got[i]-tt.want[i]) > 1e-9 {
					t.Fatalf("LightSweep() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestCity_sees(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		x0, y0, x1, y1 float64
		want           bool
	}{
		{name: "through the wall", x0: 0, y0: 0, x1: 200, y1: 0, want: false},
		{name: "over the wall", x0: 0, y0: -80, x1: 200, y1: -80, want: true},
		{name: "stopping short of the wall", x0: 0, y0: 0, x1: 90, y1: 0, want: true},
		{name: "same point", x0: 5, y0: 5, x1: 5, y1: 5, want: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := wallCity().sees(tt.x0, tt.y0, tt.x1, tt.y1); got != tt.want {
				t.Fatalf("sees() = %t, want %t", got, tt.want)
			}
		})
	}
}
