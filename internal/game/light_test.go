package game

import (
	"math"
	"testing"
)

func TestNewLightShader(t *testing.T) {
	t.Parallel()

	if _, err := newLightShader(); err != nil {
		t.Fatal(err)
	}
}

func TestAlbedoRestoresNightColourUnderNightAmbient(t *testing.T) {
	t.Parallel()

	for _, night := range [][3]uint8{{32, 36, 51}, {43, 64, 91}, {58, 61, 76}, {29, 62, 54}} {
		surface := albedo(night[0], night[1], night[2])
		got := [3]float64{
			float64(surface.R) * nightAmbient[0],
			float64(surface.G) * nightAmbient[1],
			float64(surface.B) * nightAmbient[2],
		}
		for c := range got {
			if math.Abs(got[c]-float64(night[c])) > 1 {
				t.Errorf("albedo%v lit by night ambient = %v, want %v", night, got, night)
				break
			}
		}
	}
}

func TestAlbedoClampsInsteadOfWrapping(t *testing.T) {
	t.Parallel()

	if got := albedo(255, 255, 255); got.R != 255 || got.G != 255 || got.B != 255 {
		t.Errorf("albedo(255,255,255) = %v, want channels clamped at 255", got)
	}
}

func TestIsWindowLitLeavesSomeDark(t *testing.T) {
	t.Parallel()

	lit, total := 0, 0
	for x := 0; x < 800; x += 8 {
		total++
		if isWindowLit(x, 120) {
			lit++
		}
	}
	if lit == 0 || lit == total {
		t.Fatalf("%d of %d windows lit, want a mix of lit and dark", lit, total)
	}
}

func TestPropTintStaysVisibleAtNight(t *testing.T) {
	t.Parallel()

	night, noon := propTint(skyAt(2)), propTint(skyAt(12))
	for c := range night {
		if night[c] < 0.5 || night[c] > 1 || noon[c] != 1 {
			t.Fatalf("night tint %v, noon tint %v: want night within 0.5..1 and noon at full light", night, noon)
		}
	}
}
