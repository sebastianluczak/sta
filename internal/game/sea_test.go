package game

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestNewWaterShader(t *testing.T) {
	t.Parallel()

	if _, err := newWaterShader(); err != nil {
		t.Fatal(err)
	}
}

func TestWaterUniforms(t *testing.T) {
	t.Parallel()

	var view ebiten.GeoM
	view.Translate(-1000, -500)
	view.Scale(2, 2)
	view.Translate(384, 256)

	got := waterUniforms(view, image.Rect(0, 0, 4160, 3136), []image.Rectangle{image.Rect(10, 0, 20, 30)}, 1.5)

	origin := got["Origin"].([]float32)
	// The screen's top-left sits 192 world pixels left of and 128 above the camera at 2x.
	if math.Abs(float64(origin[0])-808) > 1e-3 || math.Abs(float64(origin[1])-372) > 1e-3 {
		t.Errorf("Origin = %v, want [808 372]", origin)
	}
	if got["Scale"].(float32) != 2 {
		t.Errorf("Scale = %v, want 2", got["Scale"])
	}
	if got["Time"].(float32) != 1.5 {
		t.Errorf("Time = %v, want 1.5", got["Time"])
	}
	mouths := got["Mouths"].([]float32)
	if len(mouths) != 16 || mouths[0] != 10 || mouths[3] != 30 || mouths[4] >= 0 {
		t.Errorf("Mouths = %v, want the one mouth first and the other slots parked off the map", mouths)
	}
	if land := got["Land"].([]float32); land[2] != 4160 || land[3] != 3136 {
		t.Errorf("Land = %v, want max corner (4160, 3136)", land)
	}
}

func TestRiverMouths(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	mouths := riverMouths(city)
	if len(mouths) == 0 || len(mouths) > 4 {
		t.Fatalf("got %d river mouths, want between 1 and 4 for the shader's slots", len(mouths))
	}
	for _, mouth := range mouths {
		if mouth.Min.Y > city.Bounds.Min.Y && mouth.Max.Y < city.Bounds.Max.Y {
			t.Errorf("mouth %v does not reach the top or bottom edge", mouth)
		}
	}
	for _, water := range city.Water {
		if water.Min.X == 11*256+64 && len(mouths) > 0 && slices.Contains(mouths, water) {
			t.Errorf("the inland lake %v is not a river mouth", water)
		}
	}
}
