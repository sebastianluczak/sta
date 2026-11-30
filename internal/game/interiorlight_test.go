package game

import (
	"image"
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

// roomWithBox is a 100 by 100 building with a lamp to one side of the middle and a tall box beyond it.
func roomWithBox() drive.Interior {
	return drive.Interior{
		Building: image.Rect(0, 0, 100, 100),
		Floor:    image.Rect(4, 4, 96, 96),
		Furniture: []drive.Furniture{
			{Rect: image.Rect(60, 40, 70, 60), Kind: drive.FurnitureShelf, Height: 30},
		},
		Lamps: []image.Point{{X: 40, Y: 50}},
	}
}

func TestSegmentHitsBox(t *testing.T) {
	t.Parallel()

	box := solidBox{lo: [3]float64{10, 10, 0}, hi: [3]float64{20, 20, 10}}
	cases := []struct {
		name string
		a, b [3]float64
		want bool
	}{
		{"straight through", [3]float64{0, 15, 5}, [3]float64{30, 15, 5}, true},
		{"passes beside", [3]float64{0, 25, 5}, [3]float64{30, 25, 5}, false},
		{"passes over the top", [3]float64{0, 15, 12}, [3]float64{30, 15, 12}, false},
		{"stops short", [3]float64{0, 15, 5}, [3]float64{8, 15, 5}, false},
		{"dives into the top", [3]float64{15, 15, 20}, [3]float64{15, 15, 5}, true},
		{"slants over then under", [3]float64{0, 15, 30}, [3]float64{30, 15, -10}, true},
		{"slants over and stays over", [3]float64{0, 15, 40}, [3]float64{30, 15, 25}, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := segmentHitsBox(tt.a, tt.b, box); got != tt.want {
				t.Errorf("segmentHitsBox(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func brightness(light [3]float32) float32 { return light[0] + light[1] + light[2] }

func TestBakeLightsTheFloorUnderALampAndFadesWithDistance(t *testing.T) {
	t.Parallel()

	baked := bakeInterior(roomWithBox())
	under, _ := baked.at(40.5, 50.5)
	near, _ := baked.at(40.5, 20.5)
	far, _ := baked.at(10.5, 90.5)
	if !(brightness(under) > brightness(near) && brightness(near) > brightness(far) && brightness(far) > 0) {
		t.Errorf("light under the lamp %v, thirty pixels off %v, far corner %v: want it to fade with distance but still reach",
			under, near, far)
	}
	if under[0] <= under[2] {
		t.Errorf("light %v should be warm: more red than blue", under)
	}
}

func TestBakeThrowsShadowBehindFurniture(t *testing.T) {
	t.Parallel()

	baked := bakeInterior(roomWithBox())
	// The lamp is at (40, 50) and the box spans x 60..70. Seen from the lamp, (80, 50) is hidden behind it and (80, 80)
	// is not, though it is further away.
	shadowed, _ := baked.at(80.5, 50.5)
	open, _ := baked.at(80.5, 80.5)
	if brightness(shadowed) >= brightness(open)*0.5 {
		t.Errorf("behind the box the light is %v, in the open at the same distance %v: want a clear shadow", shadowed, open)
	}
	lit, _ := baked.at(55.5, 50.5)
	if brightness(lit) <= brightness(shadowed) {
		t.Errorf("in front of the box the light is %v, behind it %v", lit, shadowed)
	}
}

func TestBakeLightsFurnitureTops(t *testing.T) {
	t.Parallel()

	baked := bakeInterior(roomWithBox())
	top, _ := baked.at(65.5, 50.5)
	floorBeside, _ := baked.at(65.5, 80.5)
	if brightness(top) <= 0 {
		t.Fatal("the top of the shelf is in darkness: it must not shadow itself")
	}
	if brightness(top) <= brightness(floorBeside) {
		t.Errorf("a shelf top %v should catch more lamp light than the floor %v: it is nearer the ceiling", top, floorBeside)
	}
}

func TestShadowsGrowWithTheHeightOfTheFurniture(t *testing.T) {
	t.Parallel()

	shadowLength := func(height int) int {
		room := roomWithBox()
		room.Furniture[0].Height = height
		baked := bakeInterior(room)
		length := 0
		for x := 71; x < 96; x++ {
			if light, _ := baked.at(float64(x)+0.5, 50.5); brightness(light) < 0.3 {
				length++
			}
		}
		return length
	}
	if low, high := shadowLength(8), shadowLength(40); high <= low {
		t.Errorf("a 40 pixel box throws a shadow of %d pixels, an 8 pixel box %d: taller things should throw longer shadows", high, low)
	}
}

func TestOpennessDarkensCornersAndSparesTheMiddleAndFurnitureTops(t *testing.T) {
	t.Parallel()

	room := roomWithBox()
	middle := openness(room, 30.5, 80.5, false)
	againstWall := openness(room, 4.5, 80.5, false)
	againstShelf := openness(room, 59.5, 50.5, false)
	onShelf := openness(room, 65.5, 50.5, true)
	if middle < 0.95 {
		t.Errorf("open floor has openness %v, want about 1", middle)
	}
	if againstWall >= middle*0.7 || againstShelf >= middle*0.7 {
		t.Errorf("openness against a wall %v and a shelf %v should be well below the open floor's %v", againstWall, againstShelf, middle)
	}
	if onShelf != 1 {
		t.Errorf("the top of a shelf has openness %v, want 1: nothing stands on it", onShelf)
	}
	for _, v := range []float64{middle, againstWall, againstShelf} {
		if v < 0.2 || v > 1 {
			t.Errorf("openness %v out of range: corners must stay readable", v)
		}
	}
}

func TestBakedLightCoversTheBuildingAndEncodesIntoAnOpaqueImage(t *testing.T) {
	t.Parallel()

	baked := bakeInterior(roomWithBox())
	img := baked.image()
	if img.Bounds() != image.Rect(0, 0, 100, 100) {
		t.Fatalf("image is %v, want one pixel per building pixel", img.Bounds())
	}
	for _, p := range [...]image.Point{{0, 0}, {40, 50}, {99, 99}, {65, 50}} {
		if got := img.RGBAAt(p.X, p.Y); got.A != 255 {
			t.Errorf("pixel %v has alpha %d, want opaque: the shader reads it as plain data", p, got.A)
		}
	}
	lamp, _ := baked.at(40.5, 50.5)
	want := math.Min(255, float64(lamp[0])/lampEncode*255+0.5)
	if got := float64(img.RGBAAt(40, 50).R); math.Abs(got-want) > 1 {
		t.Errorf("red under the lamp encodes as %v, want %v: the shader multiplies by %v", got, want, lampEncode)
	}
	for i, v := range baked.lamp {
		if v < 0 || math.IsNaN(float64(v)) {
			t.Fatalf("lamp light %d is %v", i, v)
		}
	}
}

func TestGunShopBakeStaysInRangeOfTheEncoding(t *testing.T) {
	t.Parallel()

	in := gunShop(t)
	baked := bakeInterior(in)
	peak := float32(0)
	for _, v := range baked.lamp {
		peak = max(peak, v)
	}
	if peak <= 0.3 || peak >= lampEncode {
		t.Errorf("brightest baked light is %v: want it visible but inside the encoding range of %v", peak, lampEncode)
	}
	for _, lamp := range in.Lamps {
		light, _ := baked.at(float64(lamp.X)+0.5, float64(lamp.Y)+0.5)
		if brightness(light) <= 0.2 {
			t.Errorf("the floor under the lamp at %v is dark: %v", lamp, light)
		}
	}
}

func TestBakeLookupClampsToTheBuilding(t *testing.T) {
	t.Parallel()

	baked := bakeInterior(roomWithBox())
	inside, _ := baked.at(0.5, 0.5)
	outside, _ := baked.at(-50, -50)
	if inside != outside {
		t.Errorf("a point far outside reads %v, want the nearest corner's %v", outside, inside)
	}
}
