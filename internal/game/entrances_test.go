package game

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestInteriorZoomEasesInAndOut(t *testing.T) {
	t.Parallel()

	screen := image.Rect(0, 0, drive.Width*defaultResolution, drive.Height*defaultResolution)
	bounds := image.Rect(0, 0, 160, 112)
	target := fitZoom(bounds, screen, defaultResolution)
	if target <= 1 {
		t.Fatalf("fit zoom %.2f should magnify the building", target)
	}

	zoom := 1.0
	for range 10 * drive.TicksPerSecond {
		zoom = easeZoom(zoom, target)
		if zoom > target {
			t.Fatalf("indoor zoom overshot: %.3f > %.3f", zoom, target)
		}
	}
	if zoom != target {
		t.Errorf("indoor zoom settled at %.3f, want %.3f", zoom, target)
	}

	// Leaving the building eases back to the outdoor scale.
	for range 10 * drive.TicksPerSecond {
		zoom = easeZoom(zoom, 1)
	}
	if zoom != 1 {
		t.Errorf("outdoor zoom settled at %.3f, want 1", zoom)
	}
}

func TestFitZoomNeverExceedsNativeResolution(t *testing.T) {
	t.Parallel()

	screen := image.Rect(0, 0, drive.Width*defaultResolution, drive.Height*defaultResolution)
	// A 1x1 building would otherwise ask for a scale of over 1000.
	zoom := fitZoom(image.Rect(0, 0, 1, 1), screen, defaultResolution)
	if zoom > float64(defaultResolution) {
		t.Errorf("fit zoom %.2f exceeds native resolution %d", zoom, defaultResolution)
	}
	if zoom < 1 {
		t.Errorf("fit zoom %.2f shrinks the world", zoom)
	}
}

func TestInteriorPromptKeyAndHelpListI(t *testing.T) {
	t.Parallel()

	found := false
	for _, line := range helpLines {
		if line[0] == "I" {
			found = true
			break
		}
	}
	if !found {
		t.Error("the help card does not mention the I key for entering buildings")
	}

	// The city must expose at least one building door for the I key to act on.
	if len(drive.New().City().Entrances) == 0 {
		t.Fatal("the city has no building doors")
	}
}

func TestDrawInteriorFramesTheBuilding(t *testing.T) {
	t.Parallel()

	screen := ebiten.NewImage(drive.Width*defaultResolution, drive.Height*defaultResolution)
	defer screen.Deallocate()

	interior := drive.DetailedBank(image.Rect(100, 100, 260, 212))
	zoom := fitZoom(interior.Bounds, screen.Bounds(), defaultResolution)
	view := newInteriorView(interior, 180, 150, screen.Bounds(), zoom)
	geo := interiorTransform(view)

	// The camera's focal point lands at the screen centre.
	x, y := geo.Apply(view.worldX, view.worldY)
	cx, cy := float64(screen.Bounds().Dx())/2, float64(screen.Bounds().Dy())/2
	if math.Abs(x-cx) > 1 || math.Abs(y-cy) > 1 {
		t.Errorf("focal point drawn at (%.1f, %.1f), want (%.1f, %.1f)", x, y, cx, cy)
	}
}
