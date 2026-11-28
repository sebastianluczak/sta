package game

import (
	"image"
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestTowelsAndUmbrellasAreDrawnInEveryColour(t *testing.T) {
	t.Parallel()

	seen := map[[3]uint8]bool{}
	for i, base := range towelPalette {
		towel := renderTowel(base)
		if towel.Bounds().Dx() != towelLength || towel.Bounds().Dy() != towelWidth {
			t.Fatalf("towel %d is %v, want %dx%d", i, towel.Bounds().Size(), towelLength, towelWidth)
		}
		if opaquePixels(towel) != towelLength*towelWidth {
			t.Errorf("towel %d has holes in it", i)
		}
		stripe := towel.NRGBAAt(3, 3)
		if luminance(stripe) < 200 || towel.NRGBAAt(6, 3) == stripe {
			t.Errorf("towel %d: stripe %v should be pale against the cloth %v", i, stripe, towel.NRGBAAt(6, 3))
		}
		c := towel.NRGBAAt(7, 3)
		seen[[3]uint8{c.R, c.G, c.B}] = true
	}
	if len(seen) != drive.TowelColors {
		t.Errorf("%d distinct towel colours, want %d", len(seen), drive.TowelColors)
	}
}

func TestUmbrellaIsAShadedRoundCanopyWithPanels(t *testing.T) {
	t.Parallel()

	img := renderUmbrella(towelPalette[0])
	size := 2*umbrellaRadius + 2
	if img.Bounds().Dx() != size {
		t.Fatalf("umbrella is %d wide, want %d", img.Bounds().Dx(), size)
	}
	area := math.Pi * umbrellaRadius * umbrellaRadius
	if n := float64(opaquePixels(img)); n < 0.9*area || n > 1.1*area {
		t.Errorf("umbrella covers %.0f pixels, want about %.0f for a round canopy", n, area)
	}
	if img.NRGBAAt(0, 0).A != 0 {
		t.Error("the corners of the umbrella should be clear")
	}
	panels := map[[3]uint8]bool{}
	for angle := 0.0; angle < 2*math.Pi; angle += math.Pi / 8 {
		x := size/2 + int(math.Round(8*math.Cos(angle)))
		y := size/2 + int(math.Round(8*math.Sin(angle)))
		c := img.NRGBAAt(x, y)
		panels[[3]uint8{c.R / 40, c.G / 40, c.B / 40}] = true
	}
	if len(panels) < 2 {
		t.Error("an umbrella should alternate coloured and white panels")
	}
	rim, middle := luminance(img.NRGBAAt(size/2+umbrellaRadius-2, size/2)), luminance(img.NRGBAAt(size/2+4, size/2))
	if rim >= luminance(img.NRGBAAt(size/2-4, size/2)) && rim >= middle {
		t.Error("the canopy should look domed: darker out at the rim")
	}
}

func TestSinkingShrinksAndDarkensWithinBounds(t *testing.T) {
	t.Parallel()

	if sinkScale(0) != 1 || math.Abs(sinkScale(1)-(1-sinkShrink)) > 1e-12 {
		t.Errorf("sink scale %v at the surface and %v under", sinkScale(0), sinkScale(1))
	}
	if sinkScale(-3) != 1 || sinkScale(7) != sinkScale(1) {
		t.Error("sink scale must stay within its bounds")
	}
	r0, g0, b0 := sinkTint(0)
	if r0 != 1 || g0 != 1 || b0 != 1 {
		t.Errorf("a car afloat is tinted (%v, %v, %v), want none", r0, g0, b0)
	}
	r1, g1, b1 := sinkTint(1)
	if !(r1 < g1 && g1 < 0.6 && b1 > r1) {
		t.Errorf("a sunk car tints (%v, %v, %v), want it dark and tinted blue-green", r1, g1, b1)
	}
	previous := float32(1)
	for sink := 0.1; sink <= 1; sink += 0.1 {
		_, g, _ := sinkTint(sink)
		if g > previous {
			t.Fatalf("the car got brighter as it sank, at %.1f", sink)
		}
		previous = g
	}
}

func TestSeaParticles(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.splashIn(10, 20)
	counts := map[sparkKind]int{}
	for _, p := range shower.sparks {
		counts[p.kind]++
		if p.x != 10 || p.y != 20 {
			t.Fatalf("a droplet starts at (%v, %v), want the splash", p.x, p.y)
		}
	}
	if counts[kindSpray] != 24 || len(shower.rings) != 1 || !shower.rings[0].water || shower.rings[0].reach <= 0 {
		t.Errorf("splash: %v with %d rings (%+v), want 24 droplets and one water ripple", counts, len(shower.rings), shower.rings)
	}
	shower = newSparkShower()
	shower.spray(0, 0)
	shower.bubble(0, 0)
	shower.ripple(0, 0)
	kinds := map[sparkKind]int{}
	for _, p := range shower.sparks {
		kinds[p.kind]++
	}
	if kinds[kindSpray] != 2 || kinds[kindBubble] != 1 || len(shower.rings) != 1 {
		t.Errorf("spray %d bubble %d rings %d, want 2, 1 and 1", kinds[kindSpray], kinds[kindBubble], len(shower.rings))
	}
	for range 3 * drive.TicksPerSecond {
		shower.step()
	}
	if len(shower.sparks) != 0 || len(shower.rings) != 0 {
		t.Error("the spray and ripples should be gone in a few seconds")
	}
	if ringReach != drive.ShockRadius {
		t.Error("blast rings must still reach as far as the shockwave")
	}
}

func TestMinimapShowsTheBeach(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	img := renderMinimap(city)
	at := func(x, y float64) image.Point {
		return image.Pt(int(x/minimapScale)+minimapMargin, int(y/minimapScale)+minimapMargin)
	}
	mid := float64(city.Bounds.Min.Y + city.Bounds.Dy()/2)
	sand := at(float64(city.Bounds.Min.X)-drive.BeachWidth/2, mid)
	if got := img.RGBAAt(sand.X, sand.Y); got != minimapSand {
		t.Errorf("the beach shows as %v, want sand %v", got, minimapSand)
	}
	sea := at(float64(city.Bounds.Min.X)-drive.BeachWidth-80, mid)
	if got := img.RGBAAt(sea.X, sea.Y); got != minimapSea {
		t.Errorf("the sea shows as %v, want %v", got, minimapSea)
	}
	river := city.Water[0]
	channel := at(float64(river.Min.X+river.Dx()/2), float64(city.Bounds.Min.Y)-60)
	if got := img.RGBAAt(channel.X, channel.Y); got != minimapWater {
		t.Errorf("the river's channel across the beach shows as %v, want water", got)
	}

	// The map window stays on the picture even when the player is well out to sea.
	far := city.Playable
	for _, corner := range [...]image.Point{far.Min, far.Max, {far.Min.X, far.Max.Y}, {far.Max.X, far.Min.Y}} {
		cx, cy := corner.X/minimapScale+minimapMargin, corner.Y/minimapScale+minimapMargin
		crop := image.Rect(cx-minimapViewW/2, cy-minimapViewH/2, cx+minimapViewW/2, cy+minimapViewH/2)
		if !crop.In(img.Bounds()) {
			t.Errorf("the map window %v around %v spills off the picture", crop, corner)
		}
	}
}

func TestDeathWords(t *testing.T) {
	t.Parallel()

	if deathWord(drive.DeathDrowned) != "DROWNED" || deathWord(drive.DeathOther) != "WASTED" {
		t.Errorf("death words %q and %q", deathWord(drive.DeathDrowned), deathWord(drive.DeathOther))
	}
}
