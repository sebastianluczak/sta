package game

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func nrgba(c color.RGBA) color.NRGBA { return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255} }

func TestEveryPedestrianSpriteFitsItsCanvas(t *testing.T) {
	t.Parallel()

	for i, look := range pedLooks {
		for frame := range 2 {
			img := renderPed(look, frame)
			if img.Bounds().Dx() != pedSpriteSize || img.Bounds().Dy() != pedSpriteSize {
				t.Fatalf("look %d frame %d is %v, want %dx%d", i, frame, img.Bounds().Size(), pedSpriteSize, pedSpriteSize)
			}
			if n := opaquePixels(img); n < 30 || n > 75 {
				t.Errorf("look %d frame %d has %d opaque pixels, want a person's worth (30..75)", i, frame, n)
			}
			if img.NRGBAAt(0, 8).A != 0 || img.NRGBAAt(8, 8).A != 0 {
				t.Errorf("look %d frame %d should leave the corners clear", i, frame)
			}
		}
		down := renderPedDown(look)
		if n := opaquePixels(down); n < 25 || n > 70 {
			t.Errorf("look %d lying down has %d opaque pixels, want 25..70", i, n)
		}
	}
}

func TestOutfitsAreAllDifferent(t *testing.T) {
	t.Parallel()

	for a := range pedLooks {
		for b := a + 1; b < len(pedLooks); b++ {
			if n := differences(renderPed(pedLooks[a], 0), renderPed(pedLooks[b], 0)); n < 15 {
				t.Errorf("outfits %d and %d differ in only %d pixels", a, b, n)
			}
		}
	}
	skins := map[color.RGBA]bool{}
	for _, look := range pedLooks[:drive.PedLooks] {
		skins[look.skin] = true
	}
	if len(skins) < 4 {
		t.Errorf("only %d skin tones across the crowd, want a mix", len(skins))
	}
}

func TestWalkingSwapsArmsAndFeet(t *testing.T) {
	t.Parallel()

	for i, look := range pedLooks {
		a, b := renderPed(look, 0), renderPed(look, 1)
		if n := differences(a, b); n < 6 {
			t.Errorf("look %d: the two walking frames differ in only %d pixels", i, n)
		}
		shoe := nrgba(rgb(28, 24, 30))
		if a.NRGBAAt(7, 3) != shoe || a.NRGBAAt(0, 5) != shoe {
			t.Errorf("look %d frame 0: expected the left foot forward and the right back", i)
		}
		if b.NRGBAAt(7, 5) != shoe || b.NRGBAAt(0, 3) != shoe {
			t.Errorf("look %d frame 1: expected the right foot forward and the left back", i)
		}
	}
}

func TestLyingDownLooksDifferentFromWalking(t *testing.T) {
	t.Parallel()

	for i, look := range pedLooks {
		if n := differences(renderPed(look, 0), renderPedDown(look)); n < 20 {
			t.Errorf("look %d lying down differs from walking in only %d pixels", i, n)
		}
	}
}

func TestHairStylesAndAccessoriesShowUp(t *testing.T) {
	t.Parallel()

	base := pedLooks[0]
	base.accessory = accNone
	var sprites []*image.NRGBA
	for _, style := range []hairStyle{hairShort, hairLong, hairBun, hairCap, hairBald} {
		look := base
		look.style = style
		sprites = append(sprites, renderPed(look, 0))
	}
	for a := range sprites {
		for b := a + 1; b < len(sprites); b++ {
			if differences(sprites[a], sprites[b]) == 0 {
				t.Errorf("hair styles %d and %d look identical from above", a, b)
			}
		}
	}

	plain := renderPed(base, 0)
	for _, acc := range []accessory{accBackpack, accShoulderBag} {
		look := base
		look.accessory = acc
		if differences(plain, renderPed(look, 0)) < 5 {
			t.Errorf("accessory %d barely shows", acc)
		}
	}
}

func TestPedestrianColoursAreWhereTheyShouldBe(t *testing.T) {
	t.Parallel()

	short := pedLooks[3] // Gray short hair, green sweater, no accessory.
	img := renderPed(short, 0)
	if img.NRGBAAt(4, 4) != nrgba(short.hair) {
		t.Errorf("back of the head is %v, want the hair colour %v", img.NRGBAAt(4, 4), short.hair)
	}
	if img.NRGBAAt(5, 4) != nrgba(short.skin) {
		t.Errorf("front of the head is %v, want the skin tone %v", img.NRGBAAt(5, 4), short.skin)
	}
	if got := luminance(img.NRGBAAt(3, 4)); got <= luminance(img.NRGBAAt(3, 1)) {
		t.Errorf("the middle of the shoulders (%.0f) should be brighter than their edge (%.0f)", got, luminance(img.NRGBAAt(3, 1)))
	}

	capped := pedLooks[2]
	img = renderPed(capped, 0)
	if img.NRGBAAt(5, 4) != nrgba(capped.capColour()) {
		t.Errorf("a cap should cover the head: got %v, want %v", img.NRGBAAt(5, 4), capped.capColour())
	}
	if img.NRGBAAt(8, 4).A == 0 {
		t.Error("a cap should have a brim reaching forward")
	}

	bald := short
	bald.style = hairBald
	if got := renderPed(bald, 0).NRGBAAt(4, 4); got != nrgba(short.skin) {
		t.Errorf("a bald head is %v, want bare skin", got)
	}
}

func TestPlayerWearsAPinkJacketAndWhiteCap(t *testing.T) {
	t.Parallel()

	player := pedLooks[playerLook]
	img := renderPed(player, 0)
	if jacket := img.NRGBAAt(4, 4); jacket.R < 150 || jacket.R <= jacket.G+40 {
		t.Errorf("the player's jacket is %v, want pink", jacket)
	}
	if cap := img.NRGBAAt(5, 4); cap.R < 200 || cap.G < 200 || cap.B < 200 {
		t.Errorf("the player's cap is %v, want white so the player stands out", cap)
	}
	for i, look := range pedLooks[:drive.PedLooks] {
		if look.shirt == player.shirt {
			t.Errorf("pedestrian outfit %d wears the player's pink", i)
		}
	}
}

func TestPedestrianShadowsAreShortAndRound(t *testing.T) {
	t.Parallel()

	if !(carShadowScale < pedShadowScale && pedShadowScale < treeShadowScale) {
		t.Errorf("shadow lengths should run car (%v) < person (%v) < tree (%v)", carShadowScale, pedShadowScale, treeShadowScale)
	}
	if pedDownShadow >= carShadowScale {
		t.Error("someone lying down should throw hardly any shadow")
	}

	disc := discPoints(10.5, 20.25, pedShadowRadius, pedShadowSegments)
	if len(disc) != pedShadowSegments {
		t.Fatalf("%d points, want %d", len(disc), pedShadowSegments)
	}
	for _, p := range disc {
		if d := math.Hypot(p.x-10.5, p.y-20.25); math.Abs(d-pedShadowRadius) > 1e-9 {
			t.Fatalf("point %v is %.3f from the centre, want %.1f", p, d, pedShadowRadius)
		}
	}
	hull := sweepPolygon(disc, 3, 0)
	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, p := range hull {
		minX, maxX = math.Min(minX, p.x), math.Max(maxX, p.x)
	}
	if math.Abs(minX-(10.5-pedShadowRadius)) > 1e-9 || math.Abs(maxX-(10.5+pedShadowRadius+3)) > 1e-9 {
		t.Errorf("shadow spans x %.2f..%.2f, want it thrown 3 px from the feet", minX, maxX)
	}
}
