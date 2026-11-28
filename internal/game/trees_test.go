package game

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestParkTrees(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	parks := 0
	for _, block := range city.Blocks {
		if block.Kind == drive.BlockPark {
			parks++
		}
	}
	trees := parkTrees(city)
	if parks == 0 || len(trees) != 16*parks {
		t.Fatalf("got %d trees for %d parks, want 16 per park", len(trees), parks)
	}
	if !slices.Equal(trees, parkTrees(city)) {
		t.Fatal("planting must be deterministic so trees never move between runs")
	}

	for _, tree := range trees {
		if tree.variant < 0 || tree.variant >= len(treeRadii) {
			t.Fatalf("tree %v has no sprite variant", tree)
		}
		radius := treeRadii[tree.variant]
		canopy := image.Rect(tree.at.X-radius, tree.at.Y-radius, tree.at.X+radius, tree.at.Y+radius)

		var park drive.Block
		for _, block := range city.Blocks {
			if block.Kind == drive.BlockPark && tree.at.In(block.Lot) {
				park = block
			}
		}
		if park.Lot.Empty() {
			t.Fatalf("tree at %v is outside every park", tree.at)
		}
		if !canopy.In(park.Lot.Inset(3)) {
			t.Errorf("canopy %v spills past the lawn of %v", canopy, park.Lot)
		}
		mid := park.Lot.Min.Add(park.Lot.Size().Div(2))
		const path = 6
		if abs(float64(tree.at.X-mid.X)) < path+float64(radius) || abs(float64(tree.at.Y-mid.Y)) < path+float64(radius) {
			t.Errorf("tree at %v overhangs the park's paths", tree.at)
		}
	}
}

func TestDrawTreeCanopy(t *testing.T) {
	t.Parallel()

	for variant, radius := range treeRadii {
		img := drawTreeCanopy(radius, uint64(variant)+1)
		opaque, tones := 0, map[[3]uint8]bool{}
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if c := img.NRGBAAt(x, y); c.A != 0 {
					opaque++
					tones[[3]uint8{c.R, c.G, c.B}] = true
				}
			}
		}
		area := math.Pi * float64(radius) * float64(radius)
		if float64(opaque) < 0.5*area || float64(opaque) > 1.5*area {
			t.Errorf("radius %d canopy covers %d pixels, want roughly %.0f", radius, opaque, area)
		}
		if len(tones) < 3 {
			t.Errorf("radius %d canopy uses %d tones, want shaded leaves", radius, len(tones))
		}
		if img.NRGBAAt(0, 0).A != 0 {
			t.Errorf("radius %d canopy corner should be transparent", radius)
		}
	}
}

func TestSweepPolygon(t *testing.T) {
	t.Parallel()

	disc := circlePoints(image.Pt(0, 0), 5, 10)
	hull := sweepPolygon(disc, 8, 0)
	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, p := range hull {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
	}
	if math.Abs(minX+5) > 1e-9 || math.Abs(maxX-13) > 1e-9 {
		t.Fatalf("swept disc spans x %.2f..%.2f, want -5..13", minX, maxX)
	}
}
