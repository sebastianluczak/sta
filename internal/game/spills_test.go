package game

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestNewSpillShader(t *testing.T) {
	t.Parallel()

	if _, err := newSpillShader(); err != nil {
		t.Fatal(err)
	}
}

func TestSpillRadiusVariesWithSeed(t *testing.T) {
	t.Parallel()

	seen := map[float64]bool{}
	for seed := 0.0; seed < 50; seed += 1.7 {
		radius := spillRadius(seed)
		if radius < 11*spillScale-1e-9 || radius > 17*spillScale+1e-9 {
			t.Fatalf("spillRadius(%v) = %v, want %v..%v", seed, radius, 11*spillScale, 17*spillScale)
		}
		seen[math.Round(radius*10)] = true
	}
	if len(seen) < 8 {
		t.Errorf("only %d distinct pool sizes across 30 seeds; pools would look alike", len(seen))
	}
}

func TestSpillUniforms(t *testing.T) {
	t.Parallel()

	var view ebiten.GeoM
	view.Translate(-100, -50)
	view.Scale(4, 4)
	view.Translate(768, 512)

	spill := drive.Spill{X: 120, Y: 70, Angle: 0.5, Seed: 9.3, Age: 2}
	poles := []drive.Pole{{Head: image.Pt(130, 60)}}
	got := spillUniforms(spill, view, skyAt(2), poles)

	origin := got["Origin"].([]float32)
	if math.Abs(float64(origin[0])-(-92)) > 1e-3 || math.Abs(float64(origin[1])-(-78)) > 1e-3 {
		t.Errorf("Origin = %v, want [-92 -78]", origin)
	}
	if got["Scale"].(float32) != 4 {
		t.Errorf("Scale = %v, want 4", got["Scale"])
	}
	lamps := got["Lamps"].([]float32)
	if len(lamps) != 4*spillLamps {
		t.Fatalf("Lamps has %d floats, want %d", len(lamps), 4*spillLamps)
	}
	if lamps[0] != 10 || lamps[1] != -10 || lamps[2] != spillLampHeight || lamps[3] != 1 {
		t.Errorf("first lamp = %v, want an offset of (10, -10) at full night brightness", lamps[:4])
	}
	for slot := 1; slot < spillLamps; slot++ {
		if lamps[4*slot+3] != 0 || lamps[4*slot+2] != spillLampHeight {
			t.Errorf("empty lamp slot %d = %v, want a dark lamp overhead so the shader never divides by zero", slot, lamps[4*slot:4*slot+4])
		}
	}
	if len(got["Sun"].([]float32)) != 4 || len(got["Moon"].([]float32)) != 4 || len(got["Sky"].([]float32)) != 3 {
		t.Error("Sun and Moon must be vec4 and Sky a vec3")
	}
}
