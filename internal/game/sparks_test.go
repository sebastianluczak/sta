package game

import (
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestSparkBurstFliesBackFromTheObstacle(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.burst(drive.Impact{X: 100, Y: 50, DirX: 1, DirY: 0, Speed: 100})

	if len(shower.sparks) < 8 || len(shower.sparks) > 42 {
		t.Fatalf("burst made %d sparks, want between 8 and 42", len(shower.sparks))
	}
	if len(shower.flashes) != 1 {
		t.Fatalf("burst made %d flashes, want 1", len(shower.flashes))
	}
	for _, sp := range shower.sparks {
		if sp.vx >= 0 {
			t.Fatalf("spark %+v is thrown into the obstacle the car was driving at", sp)
		}
		if sp.x != 100 || sp.y != 50 {
			t.Fatalf("spark starts at (%v, %v), want the point of impact", sp.x, sp.y)
		}
	}
}

func TestHarderHitsThrowMoreSparks(t *testing.T) {
	t.Parallel()

	count := func(speed float64) int {
		shower := newSparkShower()
		shower.burst(drive.Impact{DirX: 1, Speed: speed})
		return len(shower.sparks)
	}
	if soft, hard := count(30), count(130); hard <= soft {
		t.Fatalf("a hit at 130 made %d sparks, a hit at 30 made %d: harder should throw more", hard, soft)
	}
}

func TestSparksBurnOutAndSlowDown(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.burst(drive.Impact{DirX: 0, DirY: 1, Speed: 120})
	before := math.Hypot(shower.sparks[0].vx, shower.sparks[0].vy)
	for range 10 {
		shower.step()
	}
	if len(shower.sparks) == 0 {
		t.Fatal("sparks vanished after a sixth of a second")
	}
	if after := math.Hypot(shower.sparks[0].vx, shower.sparks[0].vy); after >= before {
		t.Errorf("spark sped up from %.1f to %.1f; drag should slow it", before, after)
	}
	for range 2 * drive.TicksPerSecond {
		shower.step()
	}
	if len(shower.sparks) != 0 || len(shower.flashes) != 0 {
		t.Fatalf("%d sparks and %d flashes still alive after two seconds", len(shower.sparks), len(shower.flashes))
	}
}

func TestSparkShowerIsCapped(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	for range 100 {
		shower.burst(drive.Impact{DirX: 1, Speed: 200})
	}
	if len(shower.sparks) > sparkCap {
		t.Fatalf("%d sparks alive, want at most %d", len(shower.sparks), sparkCap)
	}
}
