package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestNewRoofShader(t *testing.T) {
	t.Parallel()

	if _, err := newRoofShader(); err != nil {
		t.Fatal(err)
	}
}

func TestRoofSeedsDifferBetweenBuildings(t *testing.T) {
	t.Parallel()

	seeds := map[float32]bool{}
	total := 0
	for _, block := range drive.New().City().Blocks {
		for _, roof := range block.Buildings {
			seed := roofSeed(roof)
			if seed < 0 || seed >= 64 {
				t.Fatalf("roofSeed(%v) = %v, want [0, 64)", roof, seed)
			}
			seeds[float32(seed)] = true
			total++
		}
	}
	if total == 0 || len(seeds) < total*98/100 {
		t.Fatalf("%d distinct seeds for %d buildings; roofs would repeat", len(seeds), total)
	}
	if roofSeed(image.Rect(10, 20, 90, 120)) != roofSeed(image.Rect(10, 20, 90, 120)) {
		t.Fatal("a roof's seed must not change between frames")
	}
}

func TestRoofTones(t *testing.T) {
	t.Parallel()

	downtown := map[[3]uint8]bool{}
	for block := range 12 {
		for building := range 3 {
			tone := roofTone(block, building, drive.BlockDowntown)
			downtown[[3]uint8{tone.R, tone.G, tone.B}] = true
		}
	}
	if len(downtown) != len(roofTones) {
		t.Errorf("downtown roofs use %d tones, want all %d", len(downtown), len(roofTones))
	}
	if a, b := roofTone(1, 2, drive.BlockWarehouse), roofTone(7, 0, drive.BlockWarehouse); a != b {
		t.Errorf("warehouse tones differ: %v vs %v", a, b)
	}
}

func TestRoofUniforms(t *testing.T) {
	t.Parallel()

	var view ebiten.GeoM
	view.Translate(-100, -50)
	view.Scale(4, 4)
	view.Translate(768, 512)
	roof := image.Rect(120, 70, 200, 150)
	tone := roofTone(0, 0, drive.BlockDowntown)

	got := roofUniforms(view, roof, tone, true, skyAt(12))
	if got["Scale"].(float32) != 4 || got["Kind"].(float32) != 1 {
		t.Errorf("Scale %v Kind %v, want 4 and 1 for a warehouse", got["Scale"], got["Kind"])
	}
	if rect := got["Rect"].([]float32); rect[0] != 120 || rect[1] != 70 || rect[2] != 200 || rect[3] != 150 {
		t.Errorf("Rect = %v, want the footprint", rect)
	}
	if got := roofUniforms(view, roof, tone, false, skyAt(12))["Kind"].(float32); got != 0 {
		t.Errorf("downtown Kind = %v, want 0", got)
	}
	ambient := got["Ambient"].([]float32)
	for _, channel := range ambient {
		if channel < 0 || channel > 1 {
			t.Errorf("Ambient %v must stay within 0..1", ambient)
		}
	}
	if len(got["Sun"].([]float32)) != 4 || len(got["Moon"].([]float32)) != 4 || len(got["Tone"].([]float32)) != 3 {
		t.Error("Sun and Moon must be vec4 and Tone a vec3")
	}
}
