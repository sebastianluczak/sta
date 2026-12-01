package game

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

func TestHUDUnitFollowsTheRenderHeight(t *testing.T) {
	t.Parallel()

	cases := map[int]int{256: 1, 512: 1, 768: 2, 1024: 2, 1536: 3, 2048: 4}
	for height, want := range cases {
		if got := hudUnit(height); got != want {
			t.Errorf("hudUnit(%d) = %d, want %d", height, got, want)
		}
	}
}

func TestHUDTextSizesStayOnTheFontGrid(t *testing.T) {
	t.Parallel()

	for _, height := range [...]int{256, 512, 768, 1024, 2048} {
		u, label, clock, value := hudSizes(height)
		for _, size := range [...]float64{label, clock, value} {
			if math.Mod(size, 8) != 0 {
				t.Errorf("height %d: text size %v is not a multiple of the font's 8-pixel grid", height, size)
			}
		}
		if !(label < clock && clock < value) {
			t.Errorf("height %d: sizes %v < %v < %v should grow from label to value", height, label, clock, value)
		}
		// The biggest text is a small part of the screen (the old HUD's glyphs were over six percent of it). Tiny render
		// heights cannot go below the font's 8-pixel grid, so they get a looser bound.
		limit := 0.045
		if height < 768 {
			limit = 0.1
		}
		if value/float64(height) > limit {
			t.Errorf("height %d: the speed number is %.1f%% of the screen, want at most %.0f%%", height, 100*value/float64(height), 100*limit)
		}
		if u < 1 {
			t.Errorf("height %d: unit %d", height, u)
		}
	}
}

func TestPhaseNameCoversTheWholeDay(t *testing.T) {
	t.Parallel()

	cases := map[float64]string{0: "NIGHT", 4.9: "NIGHT", 5: "DAWN", 7.9: "DAWN", 8: "DAY", 12: "DAY", 16.9: "DAY", 17: "DUSK", 19.9: "DUSK", 20: "NIGHT", 23.9: "NIGHT"}
	for hour, want := range cases {
		if got := phaseName(hour); got != want {
			t.Errorf("phaseName(%v) = %q, want %q", hour, got, want)
		}
	}
}

func TestSpeedLabelsMatchTheClockSpeeds(t *testing.T) {
	t.Parallel()

	want := map[int]string{1: "X1", 8: "X8", 0: "PAUSED"}
	for i, multiplier := range timeSpeeds {
		if got := speedLabel(i); got != want[multiplier] {
			t.Errorf("speedLabel(%d) = %q for a clock running at x%d, want %q", i, got, multiplier, want[multiplier])
		}
	}
}

func TestSpeedometerReadings(t *testing.T) {
	t.Parallel()

	if got := kmh(65); got != 59 {
		t.Errorf("kmh(65) = %d, want 59", got)
	}
	if kmh(-65) != kmh(65) {
		t.Error("reversing should read the same as driving forwards")
	}
	if kmh(0) != 0 {
		t.Error("a stopped car should read 0")
	}
	if got := kmh(drive.MaxSpeed); got < 100 || got > 130 {
		t.Errorf("top speed reads %d km/h, want a believable figure", got)
	}

	cases := []struct {
		speed float64
		want  int
	}{{0, 0}, {1, 1}, {drive.MaxSpeed / 2, segments / 2}, {drive.MaxSpeed, segments}, {3 * drive.MaxSpeed, segments}, {-drive.MaxSpeed / 2, segments / 2}}
	for _, tt := range cases {
		if got := litSegments(tt.speed); got != tt.want {
			t.Errorf("litSegments(%v) = %d, want %d", tt.speed, got, tt.want)
		}
	}
	if segmentColour(0) != menuTeal || segmentColour(segments*3/4-1) != menuAmber || segmentColour(segments-1) != menuPink {
		t.Error("the bar should run from teal through amber to pink")
	}
}

func TestHelpShowsForAWhileThenHidesAndTogglesWithH(t *testing.T) {
	t.Parallel()

	g := &Game{helpTimer: helpSeconds}
	for range int(helpSeconds*drive.TicksPerSecond) + 5 {
		g.updateHelp(false)
	}
	if g.helpTimer != 0 || g.helpPinned {
		t.Errorf("help timer %v pinned %v after %.0f seconds, want it gone", g.helpTimer, g.helpPinned, helpSeconds)
	}
	g.updateHelp(true)
	if !g.helpPinned {
		t.Error("H should pin the help card")
	}
	g.updateHelp(false)
	if !g.helpPinned {
		t.Error("a pinned help card must stay")
	}
	g.updateHelp(true)
	if g.helpPinned || g.helpTimer != 0 {
		t.Error("H again should hide it for good")
	}
}

func TestMinimapShowsTheCity(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	img := renderMinimap(city)
	at := func(x, y int) image.Point {
		return image.Pt(x/minimapScale+minimapMargin, y/minimapScale+minimapMargin)
	}
	colourAt := func(p image.Point) [3]uint8 {
		c := img.RGBAAt(p.X, p.Y)
		return [3]uint8{c.R, c.G, c.B}
	}
	rgb := func(c [4]uint8) [3]uint8 { return [3]uint8{c[0], c[1], c[2]} }

	if got, want := img.Bounds().Dx(), (city.Bounds.Dx()+minimapScale-1)/minimapScale+2*minimapMargin; got != want {
		t.Errorf("minimap is %d wide, want %d", got, want)
	}
	if colourAt(image.Pt(2, 2)) != rgb([4]uint8{minimapSea.R, minimapSea.G, minimapSea.B}) {
		t.Error("the margin around the island should be sea")
	}
	// Gang areas tint the ground up to the middle of each crossing, so an
	// intersection is now land (gang-tinted), never sea or water.
	if c := colourAt(at(city.StreetsX[1], city.StreetsY[1])); c == rgb([4]uint8{minimapSea.R, minimapSea.G, minimapSea.B}) || c == rgb([4]uint8{minimapWater.R, minimapWater.G, minimapWater.B}) {
		t.Errorf("an intersection should be land, got %v", c)
	}
	water := city.Water[0]
	if colourAt(at(water.Min.X+water.Dx()/2, water.Min.Y+water.Dy()/2)) != rgb([4]uint8{minimapWater.R, minimapWater.G, minimapWater.B}) {
		t.Error("the river should be water coloured")
	}
	deck := city.Bridges[0]
	if colourAt(at(deck.Min.X+deck.Dx()/2, deck.Min.Y+deck.Dy()/2)) != rgb([4]uint8{minimapRoad.R, minimapRoad.G, minimapRoad.B}) {
		t.Error("a bridge should cross the river as road")
	}
	seen := map[[3]uint8]bool{}
	for _, block := range city.Blocks {
		for _, building := range block.Buildings {
			seen[colourAt(at(building.Min.X+building.Dx()/2, building.Min.Y+building.Dy()/2))] = true
		}
		if block.Kind == drive.BlockPark {
			p := at(block.Lot.Min.X+10, block.Lot.Min.Y+10)
			if colourAt(p) != rgb([4]uint8{minimapPark.R, minimapPark.G, minimapPark.B}) {
				t.Errorf("park lot %v should be green on the map", block.Lot)
			}
		}
	}
	if !seen[rgb([4]uint8{minimapDowntown.R, minimapDowntown.G, minimapDowntown.B})] || !seen[rgb([4]uint8{minimapWarehous.R, minimapWarehous.G, minimapWarehous.B})] {
		t.Errorf("buildings should show as both downtown and warehouse roofs, saw %v", seen)
	}
}

func TestMinimapWindowStaysInsideTheImageEverywhere(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	img := renderMinimap(city)
	for _, corner := range [...]image.Point{city.Bounds.Min, city.Bounds.Max, {city.Bounds.Min.X, city.Bounds.Max.Y}, {city.Bounds.Max.X, city.Bounds.Min.Y}} {
		cx, cy := corner.X/minimapScale+minimapMargin, corner.Y/minimapScale+minimapMargin
		crop := image.Rect(cx-minimapViewW/2, cy-minimapViewH/2, cx+minimapViewW/2, cy+minimapViewH/2)
		if !crop.In(img.Bounds()) {
			t.Errorf("minimap window %v around %v spills outside the %v image", crop, corner, img.Bounds())
		}
	}
}

func TestMinimapMarksEnterableBuildings(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	img := renderMinimap(city)
	at := func(p image.Point) color.RGBA {
		return img.RGBAAt(p.X/minimapScale+minimapMargin, p.Y/minimapScale+minimapMargin)
	}
	enterable, plain, warehouses, fences := 0, 0, 0, 0
	for _, block := range city.Blocks {
		for j, building := range block.Buildings {
			// Sample a point inside the building that is clear of its door.
			sample := building.Min.Add(building.Size().Div(2))
			switch {
			case j < len(block.Interiors) && block.Interiors[j] >= 0:
				door := city.Interiors[block.Interiors[j]].Openings[0].Span
				doorPoint := door.Min.Add(door.Size().Div(2))
				if got := at(doorPoint); got != minimapDoor {
					t.Errorf("building %v: its front door at %v is %v on the map, want white", building, doorPoint, got)
				}
				if block.Kind == drive.BlockGunShop {
					// It keeps its own colours: only the door is marked.
					if got := at(sample); got != minimapDowntown {
						t.Errorf("gun shop roof is %v on the map, want %v", got, minimapDowntown)
					}
					continue
				}
				want := minimapEnter
				switch city.Interiors[block.Interiors[j]].Kind {
				case drive.InteriorWarehouse:
					want = minimapLoot
					warehouses++
				case drive.InteriorFence:
					want = minimapFence
					fences++
				case drive.InteriorBank:
					want = minimapBank
				}
				if got := at(sample); got != want {
					t.Errorf("enterable building %v is %v on the map, want %v", building, got, want)
				}
				enterable++
			case block.Kind == drive.BlockDowntown:
				if got := at(sample); got != minimapDowntown {
					t.Errorf("solid building %v is %v on the map, want %v", building, got, minimapDowntown)
				}
				plain++
			}
		}
	}
	if enterable < 100 || plain < 50 || warehouses < 50 || fences != 1 {
		t.Errorf("%d enterable (%d warehouses, %d fences) and %d solid downtown buildings marked", enterable, warehouses, fences, plain)
	}
}

// testHUD builds a HUD for a window of a given height, as the game would.
func testHUD(t *testing.T, height int) *hud {
	t.Helper()
	font, err := newMenuFont()
	if err != nil {
		t.Fatal(err)
	}
	g := &Game{sim: drive.New(), menuFont: font}
	return g.newHUD(ebiten.NewImage(height*3/2, height), skyAt(12))
}

func TestCardsUnderTheClockStartBelowIt(t *testing.T) {
	t.Parallel()

	for _, height := range []int{384, 768, 1152, 1536} {
		h := testHUD(t, height)
		// The clock card has three rows: time, part of the day and speed, and days lived.
		rows := 2*h.pad + h.clock + 2*(h.gap*0.5+h.label)
		if got := h.clockCardHeight(); math.Abs(got-rows) > 1e-9 {
			t.Errorf("height %d: the clock card is %v tall, want its three rows to fit in %v", height, got, rows)
		}
		below := h.margin + h.clockCardHeight() + h.gap*0.6
		if below <= h.margin+2*h.pad+h.clock+h.gap*0.5+h.label {
			t.Errorf("height %d: cards under the clock start at %v, no lower than the old two-row card ended", height, below)
		}
	}
}

func TestWantedCardIsWideEnoughForEveryCaption(t *testing.T) {
	t.Parallel()

	for _, height := range []int{384, 768, 1152, 1536} {
		h := testHUD(t, height)
		width := h.wantedCardWidth()
		for _, state := range wantedStates {
			if need := h.width(wantedLine(state), h.label) + 2*h.pad; need > width+1e-9 {
				t.Errorf("height %d: %q needs %v but the card is %v wide", height, wantedLine(state), need, width)
			}
		}
		if stars := 2*h.pad + 5*h.label*1.1*2.2; width < stars-1e-9 {
			t.Errorf("height %d: the card is %v wide, too narrow for its stars (%v)", height, width, stars)
		}
	}
	if len(wantedStates) != 2 || wantedStates[0] != "SEARCHING" || wantedStates[1] != "SPOTTED" {
		t.Errorf("wanted captions %v changed: check the card still fits them", wantedStates)
	}
}

func TestDistrictLabelNamesTheDistrict(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	if len(city.Districts) == 0 {
		t.Fatal("the city has no districts")
	}
	bi := city.Districts[0].Blocks[0]
	mid := city.Blocks[bi].Lot.Min.Add(city.Blocks[bi].Lot.Size().Div(2))
	_, district, ok := districtLabel(city, float64(mid.X), float64(mid.Y))
	if !ok || district == "" {
		t.Fatalf("districtLabel at a block gave district %q, %v", district, ok)
	}
	if district != city.Districts[0].Name {
		t.Errorf("label names district %q, want %q", district, city.Districts[0].Name)
	}
}

func TestDistrictLabelIsEmptyOffTheMap(t *testing.T) {
	t.Parallel()

	if _, _, ok := districtLabel(drive.New().City(), -10000, -10000); ok {
		t.Error("a point in the sea has a district label")
	}
}

func TestDistrictCardFitsLongNames(t *testing.T) {
	t.Parallel()

	// The longest street and district names the city can produce; each must fit the card, shrinking if need be.
	longestStreet := "Hollow Lane"
	longestDistrict := "Kestrel Heights"
	for _, height := range []int{384, 768, 1152, 1536} {
		h := testHUD(t, height)
		cardW := math.Round(h.h*0.2*minimapViewW/minimapViewH) + float64(4*h.u)
		inner := cardW - 2*h.pad
		for _, line := range []string{longestStreet, longestDistrict} {
			size := h.fitSize(line, inner)
			if w := h.width(line, size); w > inner+1e-9 {
				t.Errorf("height %d: %q is %v wide at size %v, over the card's %v", height, line, w, size, inner)
			}
		}
		if cardW > h.w-2*h.margin {
			t.Errorf("height %d: the card is %v wide, wider than the screen allows (%v)", height, cardW, h.w-2*h.margin)
		}
	}
}
