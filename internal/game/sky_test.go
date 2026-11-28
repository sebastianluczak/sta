package game

import (
	"math"
	"testing"
)

func TestSkyAtWrapsMidnight(t *testing.T) {
	t.Parallel()

	if skyAt(0) != skyAt(24) || skyAt(0) != skyAt(48) || skyAt(-24) != skyAt(0) {
		t.Fatal("sky should repeat every 24 hours")
	}
}

func TestSkyAtIsContinuous(t *testing.T) {
	t.Parallel()

	prev := skyAt(0)
	for step := 1; step <= 24*60; step++ {
		next := skyAt(float64(step) / 60)
		for c := range next.ambient {
			if math.Abs(float64(next.ambient[c]-prev.ambient[c])) > 0.02 {
				t.Fatalf("ambient jumps at %s: %v -> %v", formatClock(float64(step)/60), prev.ambient, next.ambient)
			}
		}
		if math.Abs(next.lamps-prev.lamps) > 0.05 || math.Abs(next.windows-prev.windows) > 0.05 {
			t.Fatalf("lamps or windows jump at %s", formatClock(float64(step)/60))
		}
		prev = next
	}
}

func TestSkyAtDayAndNight(t *testing.T) {
	t.Parallel()

	noon, night := skyAt(12), skyAt(2)
	if noon.ambient != [3]float32{1, 1, 1} || noon.lamps != 0 || noon.windows != 0 {
		t.Errorf("noon = %+v, want full white light with lamps and windows off", noon)
	}
	if night.lamps != 1 || night.windows != 1 {
		t.Errorf("night lamps/windows = %v/%v, want both fully on", night.lamps, night.windows)
	}
	if noon.shadows[0].alpha <= 0 || noon.shadows[1].alpha != 0 {
		t.Errorf("noon shadows = %+v, want only the sun's", noon.shadows)
	}
	if night.shadows[0].alpha != 0 || night.shadows[1].alpha <= 0 {
		t.Errorf("night shadows = %+v, want only the moon's", night.shadows)
	}
}

func TestSkyAtSunShadow(t *testing.T) {
	t.Parallel()

	morning, noon, evening := skyAt(8).shadows[0], skyAt(12.5).shadows[0], skyAt(17).shadows[0]
	if morning.dx >= 0 || evening.dx <= 0 {
		t.Errorf("shadows should fall west in the morning (%v) and east in the evening (%v)", morning.dx, evening.dx)
	}
	if noon.dy >= 0 {
		t.Errorf("noon shadow dy = %v, want it thrown north (negative)", noon.dy)
	}
	if math.Hypot(noon.dx, noon.dy) >= math.Hypot(morning.dx, morning.dy) {
		t.Error("the low morning sun should throw a longer shadow than the noon sun")
	}
}

func TestFormatClock(t *testing.T) {
	t.Parallel()

	cases := map[float64]string{0: "00:00", 9.25: "09:15", 21.5: "21:30", 23.999: "23:59", 24: "00:00"}
	for hour, want := range cases {
		if got := formatClock(hour); got != want {
			t.Errorf("formatClock(%v) = %q, want %q", hour, got, want)
		}
	}
}

func TestSkyLightDirections(t *testing.T) {
	t.Parallel()

	length := func(v [4]float32) float64 {
		return math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]))
	}
	for hour := 0.0; hour < 24; hour += 0.5 {
		sky := skyAt(hour)
		if math.Abs(length(sky.sun)-1) > 1e-5 || math.Abs(length(sky.moon)-1) > 1e-5 {
			t.Fatalf("at %s sun %v or moon %v is not a unit vector", formatClock(hour), sky.sun, sky.moon)
		}
		if sky.sun[2] <= 0 || sky.moon[2] <= 0 {
			t.Fatalf("at %s a light is below the horizon", formatClock(hour))
		}
	}

	if noon, night := skyAt(12.5), skyAt(2); noon.sun[3] != 1 || noon.moon[3] != 0 || night.sun[3] != 0 || night.moon[3] <= 0 {
		t.Errorf("sun/moon strengths wrong: noon %v %v, night %v %v", noon.sun[3], noon.moon[3], night.sun[3], night.moon[3])
	}
	if morning, evening := skyAt(8), skyAt(17); morning.sun[0] <= 0 || evening.sun[0] >= 0 {
		t.Errorf("sun should rise in the east (+x) and set in the west: morning x=%v evening x=%v", morning.sun[0], evening.sun[0])
	}
	// A shadow is thrown away from its light.
	sky := skyAt(8)
	if float64(sky.sun[0])*sky.shadows[0].dx >= 0 {
		t.Errorf("sun at x=%v throws its shadow along dx=%v, want opposite", sky.sun[0], sky.shadows[0].dx)
	}
}
