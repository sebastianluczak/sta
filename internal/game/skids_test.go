package game

import (
	"math"
	"testing"

	"github.com/sebastianluczak/sta/internal/drive"
)

// laySkid drives a car east along y = 100 for some ticks, scrubbing at the given strength, from x = 100.
func laySkid(m *skidMarks, ticks int, skid float64, onRoad bool) drive.Car {
	car := drive.Car{X: 100, Y: 100}
	for range ticks {
		m.step(car, skid, onRoad)
		car.X += 2
	}
	return car
}

func TestSkidMarks_GrippingTyresLeaveNothing(t *testing.T) {
	t.Parallel()

	var m skidMarks
	laySkid(&m, 30, 0, true)
	if len(m.segments) != 0 {
		t.Errorf("a gripping car left %d marks", len(m.segments))
	}
}

func TestSkidMarks_BothRearWheelsMarkBehindTheCar(t *testing.T) {
	t.Parallel()

	var m skidMarks
	laySkid(&m, 5, 1, true)
	if want := 2 * 4; len(m.segments) != want {
		t.Fatalf("5 ticks of skidding left %d segments, want %d (one per wheel per tick after the first)", len(m.segments), want)
	}
	var left, right int
	for _, seg := range m.segments {
		if math.Abs(seg.x1-seg.x0-2) > 1e-9 || seg.y0 != seg.y1 {
			t.Errorf("segment %+v should run 2 px east along its own line", seg)
		}
		switch {
		case math.Abs(seg.y0-(100+skidHalfTrack)) < 1e-9:
			right++
		case math.Abs(seg.y0-(100-skidHalfTrack)) < 1e-9:
			left++
		default:
			t.Errorf("segment at y = %.2f is not under a rear wheel", seg.y0)
		}
		if seg.x0 > 100+2*4-skidRearAxle+1e-9 {
			t.Errorf("segment at x = %.2f is not behind the car's centre", seg.x0)
		}
	}
	if left != 4 || right != 4 {
		t.Errorf("%d marks under the left wheel and %d under the right, want 4 each", left, right)
	}
}

func TestSkidMarks_FacingSouthTheWheelsSwapSides(t *testing.T) {
	t.Parallel()

	var m skidMarks
	car := drive.Car{X: 100, Y: 100, Angle: math.Pi / 2}
	m.step(car, 1, true)
	car.Y += 2
	m.step(car, 1, true)
	for _, seg := range m.segments {
		if math.Abs(seg.y1-(102-skidRearAxle)) > 1e-9 {
			t.Errorf("rear wheel at y = %.2f, want %.2f: behind a south-facing car", seg.y1, 102-skidRearAxle)
		}
		if math.Abs(math.Abs(seg.x1-100)-skidHalfTrack) > 1e-9 {
			t.Errorf("wheel at x = %.2f, want %.1f from the car's line", seg.x1, skidHalfTrack)
		}
	}
}

func TestSkidMarks_ALineBreaksWhenTheSkidDoes(t *testing.T) {
	t.Parallel()

	var m skidMarks
	car := drive.Car{X: 100, Y: 100}
	for i := range 20 {
		skid := 1.0
		if i >= 5 && i < 10 {
			skid = 0
		}
		m.step(car, skid, true)
		car.X += 2
	}
	for _, seg := range m.segments {
		if seg.x1-seg.x0 > 2+1e-9 {
			t.Errorf("segment %+v bridges the gap where the tyres gripped", seg)
		}
	}
	// Ticks 0-4 give 4 segments per wheel; 10-19 give 9 per wheel, as the first tick of each skid only puts a wheel down.
	if want := 2 * (4 + 9); len(m.segments) != want {
		t.Errorf("%d segments, want %d", len(m.segments), want)
	}
}

func TestSkidMarks_NoneOffTheRoad(t *testing.T) {
	t.Parallel()

	var m skidMarks
	laySkid(&m, 20, 1, false)
	if len(m.segments) != 0 {
		t.Errorf("a car on sand or in the sea left %d marks", len(m.segments))
	}
}

func TestSkidMarks_ATeleportIsNotAMark(t *testing.T) {
	t.Parallel()

	var m skidMarks
	car := drive.Car{X: 100, Y: 100}
	m.step(car, 1, true)
	car.X = 900
	m.step(car, 1, true)
	if len(m.segments) != 0 {
		t.Errorf("a jump across the map left a mark: %+v", m.segments)
	}
}

func TestSkidMarks_OldestAreRubbedOutFirst(t *testing.T) {
	t.Parallel()

	var m skidMarks
	laySkid(&m, skidCapacity, 1, true) // Twice as many segments as that, one per wheel.
	if len(m.segments) != skidCapacity {
		t.Fatalf("%d segments kept, want the cap of %d", len(m.segments), skidCapacity)
	}
	newest, oldest := 0, math.MaxInt
	for _, seg := range m.segments {
		newest, oldest = max(newest, seg.born), min(oldest, seg.born)
	}
	if newest != skidCapacity || oldest < skidCapacity/2 {
		t.Errorf("segments born from tick %d to %d, want only the latest half of %d ticks kept", oldest, newest, skidCapacity)
	}
}

func TestSkidMarks_FadeWithAge(t *testing.T) {
	t.Parallel()

	m := skidMarks{tick: 100}
	fresh := skidSegment{strength: 1, born: 100}
	tests := []struct {
		name string
		seg  skidSegment
		age  int
		want func(opacity float64) bool
		desc string
	}{
		{"just laid", fresh, 0, func(o float64) bool { return math.Abs(o-skidDarkest) < 1e-9 }, "as dark as a full skid"},
		{"still dark in the middle of its life", fresh, int(skidFadeFrom*skidLifeTicks) - 1, func(o float64) bool { return math.Abs(o-skidDarkest) < 1e-9 }, "as dark as a full skid"},
		{"fading near the end", fresh, int(0.8 * skidLifeTicks), func(o float64) bool { return o > 0 && o < skidDarkest }, "between nothing and full"},
		{"gone at the end of its life", fresh, skidLifeTicks, func(o float64) bool { return o == 0 }, "nothing"},
		{"a light skid marks lightly", skidSegment{strength: 0.25, born: 100}, 0, func(o float64) bool { return math.Abs(o-skidDarkest/4) < 1e-9 }, "a quarter of full"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := m
			m.tick += tt.age
			if got := m.opacity(tt.seg); !tt.want(got) {
				t.Errorf("opacity %.3f at age %d ticks, want %s", got, tt.age, tt.desc)
			}
		})
	}
}
