package game

import (
	"image"
	"image/color"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

var testPaint = color.RGBA{R: 52, G: 104, B: 190, A: 255}

func opaquePixels(img *image.NRGBA) int {
	n := 0
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if img.NRGBAAt(x, y).A != 0 {
				n++
			}
		}
	}
	return n
}

func differences(a, b *image.NRGBA) int {
	n := 0
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			if a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func luminance(c color.NRGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

func TestModelNumberingMatchesTheSimulation(t *testing.T) {
	t.Parallel()

	if modelPickup+1 != drive.VehicleModels {
		t.Fatalf("game draws %d models but the simulation hands out %d", modelPickup+1, drive.VehicleModels)
	}
	if taxiColour >= len(vehicleBodies) {
		t.Fatal("taxi colour is not one of the paint jobs")
	}
}

func TestEveryModelFillsTheCarFootprint(t *testing.T) {
	t.Parallel()

	for model := range drive.VehicleModels {
		img := renderCar(model, testPaint, stripeFor(testPaint), false, false)
		if img.Bounds().Dx() != carWidth || img.Bounds().Dy() != carHeight {
			t.Fatalf("model %d is %v, want %dx%d", model, img.Bounds().Size(), carWidth, carHeight)
		}
		// A car is mostly body: between two thirds and all of the sprite, with the wheels poking out at the sides.
		if n := opaquePixels(img); n < carWidth*carHeight*2/3 || n > carWidth*carHeight {
			t.Errorf("model %d has %d opaque pixels of %d", model, n, carWidth*carHeight)
		}
		for _, x := range [...]int{3, 12} {
			if img.NRGBAAt(x, 0) != rubber || img.NRGBAAt(x, carHeight-1) != rubber {
				t.Errorf("model %d has no wheel showing at x=%d", model, x)
			}
		}
	}
}

func TestModelsHaveDistinctSilhouettes(t *testing.T) {
	t.Parallel()

	var sprites [drive.VehicleModels]*image.NRGBA
	for model := range sprites {
		sprites[model] = renderCar(model, testPaint, stripeFor(testPaint), false, false)
	}
	for a := range sprites {
		for b := a + 1; b < len(sprites); b++ {
			if n := differences(sprites[a], sprites[b]); n < 15 {
				t.Errorf("models %d and %d differ in only %d pixels; they would look alike from above", a, b, n)
			}
		}
	}
}

func TestSportsCarHasARoundedNose(t *testing.T) {
	t.Parallel()

	img := renderCar(modelSports, testPaint, stripeFor(testPaint), false, false)
	for _, p := range [...]image.Point{{16, 1}, {16, 2}, {15, 1}, {1, 1}} {
		if img.NRGBAAt(p.X, p.Y).A != 0 {
			t.Errorf("sports car pixel %v should be cut away to taper the nose", p)
		}
	}
	if img.NRGBAAt(16, 4).A == 0 {
		t.Error("the nose tip itself must stay solid")
	}
}

func TestBodyIsShadedAcrossItsWidth(t *testing.T) {
	t.Parallel()

	img := renderCar(modelSedan, testPaint, stripeFor(testPaint), false, false)
	spine, side := luminance(img.NRGBAAt(14, 4)), luminance(img.NRGBAAt(14, 1))
	if spine <= side*1.2 {
		t.Errorf("bonnet spine luminance %.0f vs side %.0f: the body should read as rounded", spine, side)
	}
	if roof, boot := luminance(img.NRGBAAt(8, 3)), luminance(img.NRGBAAt(2, 3)); roof <= boot {
		t.Errorf("roof luminance %.0f should be lighter than the boot %.0f", roof, boot)
	}
}

func TestStripeFollowsThePaintButNotTheGlass(t *testing.T) {
	t.Parallel()

	plain := renderCar(modelSedan, testPaint, stripeFor(testPaint), false, false)
	striped := renderCar(modelSedan, testPaint, stripeFor(testPaint), true, false)
	if striped.NRGBAAt(14, 4) == plain.NRGBAAt(14, 4) || striped.NRGBAAt(2, 5) == plain.NRGBAAt(2, 5) {
		t.Error("stripe missing from the bonnet or the boot")
	}
	if striped.NRGBAAt(14, 3) != plain.NRGBAAt(14, 3) {
		t.Error("stripe spilled off the middle rows")
	}
	if striped.NRGBAAt(10, 4) != plain.NRGBAAt(10, 4) || striped.NRGBAAt(11, 5) != plain.NRGBAAt(11, 5) {
		t.Error("stripe was painted over the windscreen")
	}
}

func TestStripeContrastsWithPaint(t *testing.T) {
	t.Parallel()

	if light := stripeFor(color.RGBA{R: 232, G: 232, B: 238, A: 255}); light.R > 100 {
		t.Errorf("white car stripe %v should be dark", light)
	}
	if dark := stripeFor(color.RGBA{R: 58, G: 62, B: 72, A: 255}); dark.R < 200 {
		t.Errorf("black car stripe %v should be light", dark)
	}
}

func TestTaxiWearsARoofSign(t *testing.T) {
	t.Parallel()

	yellow := vehicleBodies[taxiColour]
	taxi := renderCar(modelSedan, yellow, stripeFor(yellow), false, true)
	plain := renderCar(modelSedan, yellow, stripeFor(yellow), false, false)
	if differences(taxi, plain) == 0 || luminance(taxi.NRGBAAt(8, 5)) < 200 {
		t.Error("a taxi should carry a bright sign on its roof")
	}
	if !isTaxi(modelSedan, taxiColour) || isTaxi(modelVan, taxiColour) || isTaxi(modelSedan, 0) || hasStripe(modelSedan, taxiColour) {
		t.Error("only yellow sedans are taxis, and taxis carry no stripe")
	}
}

func TestVehicleSpritesCoverEveryModelAndColour(t *testing.T) {
	t.Parallel()

	seen := map[[carWidth * carHeight * 4]uint8]bool{}
	for model := range drive.VehicleModels {
		for colour, paint := range vehicleBodies {
			img := renderCar(model, paint, stripeFor(paint), hasStripe(model, colour), isTaxi(model, colour))
			var key [carWidth * carHeight * 4]uint8
			copy(key[:], img.Pix)
			seen[key] = true
		}
	}
	if want := drive.VehicleModels * drive.VehicleColors; len(seen) != want {
		t.Errorf("%d distinct sprites, want %d", len(seen), want)
	}
}

func color255(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }
