package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestZoomForSpeed(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		speed float64
		want  float64
	}{
		{name: "rest", speed: 0, want: 1},
		{name: "top speed", speed: drive.MaxSpeed, want: minZoom},
		{name: "above top speed", speed: 3 * drive.MaxSpeed, want: minZoom},
		{name: "full reverse is the same as forward", speed: -drive.MaxSpeed, want: minZoom},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := zoomForSpeed(tt.speed); math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("zoomForSpeed(%.0f) = %.4f, want %.4f", tt.speed, got, tt.want)
			}
		})
	}

	previous := zoomForSpeed(0)
	for speed := 1.0; speed <= drive.MaxSpeed; speed++ {
		zoom := zoomForSpeed(speed)
		if zoom > previous {
			t.Fatalf("zoom grew from %.4f to %.4f while speeding up to %.0f", previous, zoom, speed)
		}
		previous = zoom
	}
}

func TestEaseZoom(t *testing.T) {
	t.Parallel()

	out := easeZoom(1, minZoom)
	in := easeZoom(minZoom, 1)
	if out >= 1 || in <= minZoom {
		t.Fatalf("zoom must move toward its target: out %.4f, in %.4f", out, in)
	}
	if 1-out <= in-minZoom {
		t.Fatalf("zooming out (%.4f) should be quicker than zooming in (%.4f)", 1-out, in-minZoom)
	}

	zoom := 1.0
	for range 10 * drive.TicksPerSecond {
		zoom = easeZoom(zoom, minZoom)
		if zoom < minZoom {
			t.Fatalf("zoom overshot its target: %.4f", zoom)
		}
	}
	if zoom != minZoom {
		t.Fatalf("zoom should settle exactly on its target, got %.6f", zoom)
	}
}

func TestWorldFilter(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		scale float64
		want  ebiten.Filter
	}{
		{name: "whole number stays crisp", scale: 4, want: ebiten.FilterNearest},
		{name: "easing back to whole number stays crisp", scale: 2.003, want: ebiten.FilterNearest},
		{name: "fractional magnification keeps hard pixels", scale: 2.2, want: ebiten.FilterPixelated},
		{name: "just above native keeps hard pixels", scale: 1.1, want: ebiten.FilterPixelated},
		{name: "shrunken view is smoothed", scale: 0.55, want: ebiten.FilterLinear},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := worldFilter(tt.scale); got != tt.want {
				t.Fatalf("worldFilter(%v) = %v, want %v", tt.scale, got, tt.want)
			}
		})
	}
}

func TestMaxResolutionNeverShrinksTheWorld(t *testing.T) {
	t.Parallel()

	// At the default (maximum) resolution even the zoomed-out view at top speed is a magnification.
	if scale := minZoom * defaultResolution; scale < 1 {
		t.Fatalf("top-speed scale %.2f would fall back to the blurring filter", scale)
	}
	if defaultResolution != maxResolution {
		t.Fatalf("default resolution %d, want the maximum %d", defaultResolution, maxResolution)
	}
}
