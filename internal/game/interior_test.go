package game

import (
	"image"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func gunShop(t *testing.T) drive.Interior {
	t.Helper()
	city := drive.New().City()
	if len(city.Interiors) == 0 {
		t.Fatal("the city has no interiors")
	}
	return city.Interiors[0]
}

func TestNewInteriorShader(t *testing.T) {
	t.Parallel()

	if _, err := newInteriorShader(); err != nil {
		t.Fatal(err)
	}
}

func TestInteriorShaderSlotsMatchTheGo(t *testing.T) {
	t.Parallel()

	want := map[string]int{
		"Boxes": interiorBoxSlots, "Kinds": interiorBoxSlots, "Heights": interiorBoxSlots, "Goods": interiorBoxSlots,
		"Openings": interiorOpenSlots, "OpenKind": interiorOpenSlots, "OpenInward": interiorOpenSlots,
		"Lamps": interiorLampSlots,
	}
	declared := regexp.MustCompile(`(?m)^var (\w+) \[(\d+)\]`).FindAllSubmatch(interiorShaderSource, -1)
	if len(declared) != len(want) {
		t.Fatalf("interior.kage declares %d arrays, want %d", len(declared), len(want))
	}
	if got := interiorUniforms(gunShop(t), ebiten.GeoM{}, skyAt(12), 1, nil)["LampScale"]; got != float32(lampEncode) {
		t.Errorf("LampScale = %v, want %v: the shader must undo the baking", got, lampEncode)
	}
	for _, match := range declared {
		name := string(match[1])
		size, _ := strconv.Atoi(string(match[2]))
		if size != want[name] {
			t.Errorf("%s holds %d in interior.kage but %d in Go", name, size, want[name])
		}
	}
}

func TestShaderSlotsCoverWhatTheGeneratorMakes(t *testing.T) {
	t.Parallel()

	if interiorBoxSlots != drive.MaxFurniture || interiorOpenSlots != drive.MaxOpenings || interiorLampSlots != drive.MaxLamps {
		t.Errorf("shader slots %d, %d, %d but the generator may make %d, %d, %d",
			interiorBoxSlots, interiorOpenSlots, interiorLampSlots, drive.MaxFurniture, drive.MaxOpenings, drive.MaxLamps)
	}
}

func TestEveryInteriorFitsTheShaderSlots(t *testing.T) {
	t.Parallel()

	for i, in := range drive.New().City().Interiors {
		if len(in.Furniture) > interiorBoxSlots || len(in.Openings) > interiorOpenSlots || len(in.Lamps) > interiorLampSlots {
			t.Errorf("interior %d has %d furniture, %d openings, %d lamps: too many for the shader",
				i, len(in.Furniture), len(in.Openings), len(in.Lamps))
		}
	}
}

func TestInteriorUniforms(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	var view ebiten.GeoM
	view.Scale(4, 4)
	view.Translate(10, 20)
	sky := skyAt(12)
	u := interiorUniforms(in, view, sky, 0.5, nil)

	lengths := map[string]int{
		"Boxes": 4 * interiorBoxSlots, "Kinds": interiorBoxSlots, "Heights": interiorBoxSlots, "Goods": interiorBoxSlots,
		"Openings": 4 * interiorOpenSlots, "OpenKind": interiorOpenSlots, "OpenInward": 2 * interiorOpenSlots,
		"Lamps": 2 * interiorLampSlots, "Origin": 2, "Rect": 4, "FloorRect": 4, "Main": 4, "Mat": 4,
		"Outdoor": 3, "Indoor": 3, "Sun": 4, "Moon": 4,
	}
	for name, want := range lengths {
		got, ok := u[name].([]float32)
		if !ok || len(got) != want {
			t.Errorf("%s = %v, want %d floats", name, u[name], want)
		}
	}

	if got := u["Scale"]; got != float32(4) {
		t.Errorf("Scale = %v, want 4", got)
	}
	if got := u["Opacity"]; got != float32(0.5) {
		t.Errorf("Opacity = %v, want 0.5", got)
	}
	// The screen's top-left corner is at world (-2.5, -5) under this view.
	if origin := u["Origin"].([]float32); origin[0] != -2.5 || origin[1] != -5 {
		t.Errorf("Origin = %v, want [-2.5 -5]", origin)
	}

	kinds, boxes := u["Kinds"].([]float32), u["Boxes"].([]float32)
	for i, piece := range in.Furniture {
		if kinds[i] != float32(piece.Kind) {
			t.Errorf("furniture %d has kind %v, want %v", i, kinds[i], piece.Kind)
		}
		local := piece.Rect.Sub(in.Building.Min)
		if boxes[4*i] != float32(local.Min.X) || boxes[4*i+3] != float32(local.Max.Y) {
			t.Errorf("furniture %d box = %v, want building pixels %v", i, boxes[4*i:4*i+4], local)
		}
	}
	for i := len(in.Furniture); i < interiorBoxSlots; i++ {
		if kinds[i] != 0 {
			t.Errorf("unused furniture slot %d has kind %v, want 0", i, kinds[i])
		}
	}
	openKinds := u["OpenKind"].([]float32)
	for i, opening := range in.Openings {
		if openKinds[i] != float32(opening.Kind) {
			t.Errorf("opening %d has kind %v, want %v", i, openKinds[i], opening.Kind)
		}
	}
	// The shader reads kind 1 as a door and 2 as a window.
	if drive.OpeningDoor != 1 || drive.OpeningWindow != 2 {
		t.Errorf("door %d and window %d: interior.kage expects 1 and 2", drive.OpeningDoor, drive.OpeningWindow)
	}
}

func TestInteriorGetsDarkerWithTheSky(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	var view ebiten.GeoM
	day := interiorUniforms(in, view, skyAt(12), 1, nil)["Indoor"].([]float32)
	night := interiorUniforms(in, view, skyAt(23), 1, nil)["Indoor"].([]float32)
	for c := range day {
		if night[c] >= day[c] {
			t.Errorf("indoor ambient channel %d is %v at night and %v at noon, want darker at night", c, night[c], day[c])
		}
	}
	if interiorLampPower(skyAt(23)) <= interiorLampPower(skyAt(12)) {
		t.Error("the shop's lamps should burn brighter at night than in the middle of the day")
	}
}

func TestInteriorCameraBlend(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	player := drive.Car{X: 100, Y: 700, Angle: 1}
	middle := image.Pt((in.Building.Min.X+in.Building.Max.X)/2, (in.Building.Min.Y+in.Building.Max.Y)/2)

	if pose, zoom := interiorCamera(player, in, 4, 0); pose != player || zoom != 4 {
		t.Errorf("at 0 the camera is %+v zoom %v, want it left on the player at zoom 4", pose, zoom)
	}
	pose, zoom := interiorCamera(player, in, 4, 1)
	if math.Abs(pose.X-float64(middle.X)) > 1e-9 || math.Abs(pose.Y-float64(middle.Y)) > 1e-9 {
		t.Errorf("at 1 the camera looks at (%v, %v), want the building's middle %v", pose.X, pose.Y, middle)
	}
	if math.Abs(zoom-4*interiorZoom) > 1e-9 {
		t.Errorf("at 1 the zoom is %v, want %v", zoom, 4*interiorZoom)
	}
	half, _ := interiorCamera(player, in, 4, 0.5)
	if half.X <= player.X || half.X >= pose.X {
		t.Errorf("halfway the camera is at x %v, want between %v and %v", half.X, player.X, pose.X)
	}
}

func TestInteriorSceneEasesInAndOut(t *testing.T) {
	t.Parallel()

	var scene interiorScene
	previous := 0.0
	ticks := 0
	for scene.blend < 1 {
		scene.step(3, true)
		ticks++
		if scene.blend < previous || ticks > 10*drive.TicksPerSecond {
			t.Fatalf("blend %v after %d ticks: it should rise steadily to 1", scene.blend, ticks)
		}
		previous = scene.blend
	}
	if want := interiorFadeSeconds * drive.TicksPerSecond; math.Abs(float64(ticks)-want) > 1 {
		t.Errorf("fade-in took %d ticks, want about %v", ticks, want)
	}
	if scene.active != 3 {
		t.Errorf("active interior %d, want the one the player entered", scene.active)
	}

	scene.step(3, true)
	if scene.blend != 1 {
		t.Errorf("blend %v after staying inside, want it held at 1", scene.blend)
	}
	scene.step(0, false)
	if scene.blend >= 1 || scene.active != 3 {
		t.Errorf("blend %v active %d after stepping out, want it falling while remembering interior 3", scene.blend, scene.active)
	}
	for range 10 * drive.TicksPerSecond {
		scene.step(0, false)
	}
	if scene.blend != 0 || scene.eased() != 0 {
		t.Errorf("blend %v after leaving for ten seconds, want the camera back on the street", scene.blend)
	}
}

func TestInteriorEasedBlendIsSmoothAndBounded(t *testing.T) {
	t.Parallel()

	previous := -1.0
	for i := 0; i <= 100; i++ {
		scene := interiorScene{blend: float64(i) / 100}
		eased := scene.eased()
		if eased < previous || eased < 0 || eased > 1 {
			t.Fatalf("eased(%v) = %v after %v: want a rising curve within [0, 1]", scene.blend, eased, previous)
		}
		previous = eased
	}
	if (interiorScene{blend: 0.5}).eased() != 0.5 {
		t.Error("the curve should pass through the middle")
	}
}

func TestInteriorTint(t *testing.T) {
	t.Parallel()

	dark := interiorTint([3]float64{0.05, 0.05, 0.05})
	bright := interiorTint([3]float64{3, 3, 3})
	for c := range dark {
		if dark[c] <= 0 || dark[c] >= bright[c] || bright[c] != 1 {
			t.Errorf("channel %d: dim light tints %v and bright light %v, want 0 < dim < bright = 1", c, dark[c], bright[c])
		}
	}
	if warm := interiorTint([3]float64{1.2, 0.8, 0.4}); !(warm[0] > warm[1] && warm[1] > warm[2]) {
		t.Errorf("warm light tints %v, want red > green > blue", warm)
	}
}

func TestLocalRect(t *testing.T) {
	t.Parallel()

	got := localRect(image.Rect(110, 220, 130, 230), image.Rect(100, 200, 300, 300))
	want := []float32{10, 20, 30, 30}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("localRect = %v, want %v", got, want)
		}
	}
}

func TestWarmBakesOnlyTheInteriorsThePlayerIsNear(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	scene := interiorScene{slots: make([]interiorSlot, len(city.Interiors))}
	near := city.Interiors[5].Building
	scene.warm(city, float64(near.Min.X+10), float64(near.Min.Y+10))

	started := 0
	for i, slot := range scene.slots {
		in := city.Interiors[i]
		wantNear := image.Pt(near.Min.X+10, near.Min.Y+10).In(in.Building.Inset(-warmReach))
		if (slot.pending != nil) != wantNear {
			t.Errorf("interior %d (%v): bake started = %v, want %v", i, in.Building, slot.pending != nil, wantNear)
		}
		if slot.pending != nil {
			started++
			baked := <-slot.pending
			if baked.size != in.Building.Size() {
				t.Errorf("interior %d baked at %v, want its building's size %v", i, baked.size, in.Building.Size())
			}
		}
	}
	if started == 0 || started > 4 {
		t.Errorf("%d bakes started for one spot, want the building the player is at and perhaps a neighbour or two", started)
	}
	if far := city.Interiors[len(city.Interiors)-1].Building; far.Min.Sub(near.Min).X < 2*warmReach && far.Min.Sub(near.Min).Y < 2*warmReach {
		t.Fatal("test needs a far interior")
	}
	if scene.slots[len(scene.slots)-1].pending != nil {
		t.Error("an interior across the city is being baked")
	}
}

// callSites counts where a Kage function is called, and how many of those calls sit inside a for loop.
func callSites(source, function string) (total, inLoops int) {
	var loops []bool // One entry per open block: whether it is a for loop.
	for _, line := range strings.Split(source, "\n") {
		code := strings.TrimSpace(line)
		if strings.HasPrefix(code, "//") {
			continue
		}
		if strings.HasPrefix(code, "}") && len(loops) > 0 {
			loops = loops[:len(loops)-1]
		}
		if !strings.HasPrefix(code, "func "+function+"(") {
			if n := strings.Count(code, function+"("); n > 0 {
				total += n
				if slices.Contains(loops, true) {
					inLoops += n
				}
			}
		}
		if strings.HasSuffix(code, "{") {
			loops = append(loops, strings.HasPrefix(code, "for "))
		}
	}
	return total, inLoops
}

func TestCallSitesFindsCallsInsideLoops(t *testing.T) {
	t.Parallel()

	const slow = "func f() {\n\tfor i := 0; i < 3; i++ {\n\t\tif Kinds[i] > 0.0 {\n\t\t\tx := paint(p)\n\t\t}\n\t}\n}\nfunc paint(p vec2) {\n}\n"
	const fast = "func f() {\n\tfor i := 0; i < 3; i++ {\n\t\tpick = i\n\t}\n\tx := paint(p)\n}\nfunc paint(p vec2) {\n}\n"
	if total, loops := callSites(slow, "paint"); total != 1 || loops != 1 {
		t.Errorf("painting in a loop reports %d calls, %d in loops, want 1 and 1", total, loops)
	}
	if total, loops := callSites(fast, "paint"); total != 1 || loops != 0 {
		t.Errorf("painting after the loop reports %d calls, %d in loops, want 1 and 0", total, loops)
	}
}

// The graphics driver builds a shader the first time it is drawn, and Direct3D unrolls its loops. Painting furniture
// or a window pane inside a loop builds a copy of the painter for every slot, which once froze the game for over a
// second the first time the player walked into a building. Each painter must be called once, from outside any loop.
func TestInteriorShaderPaintersAreNotCalledInLoops(t *testing.T) {
	t.Parallel()

	for _, painter := range []string{"paintFurniture", "glass", "floorAlbedo", "wallZone", "roomColour"} {
		total, loops := callSites(string(interiorShaderSource), painter)
		if total != 1 || loops != 0 {
			t.Errorf("interior.kage calls %s from %d places, %d inside loops; want one call outside any loop so the compiler does not unroll copies of it",
				painter, total, loops)
		}
	}
}
