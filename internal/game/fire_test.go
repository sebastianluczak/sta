package game

import (
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestCharDarkensAsACarBurns(t *testing.T) {
	t.Parallel()

	if char(0, false) != 1 {
		t.Error("a car that has not burned should keep its paint")
	}
	if got := char(burnSeconds, false); math.Abs(got-0.4) > 1e-9 {
		t.Errorf("char at the moment of explosion = %v, want 0.4", got)
	}
	if char(2*burnSeconds, false) != char(burnSeconds, false) || char(-3, false) != 1 {
		t.Error("charring must stay within its bounds")
	}
	if !(char(1, false) > char(3, false)) {
		t.Error("a car should get darker the longer it burns")
	}
	if got := char(0, true); got != 0.2 || got >= char(burnSeconds, false) {
		t.Errorf("a burnt-out wreck is %v bright, want darker than any burning car", got)
	}
}

func TestShakeFadesWithDistance(t *testing.T) {
	t.Parallel()

	if shakeFor(0) != 1 || shakeFor(shakeRange) != 0 || shakeFor(3*shakeRange) != 0 {
		t.Error("shake should be full on top of the blast and gone at range")
	}
	if got := shakeFor(shakeRange / 2); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("shakeFor(half range) = %v, want 0.5", got)
	}
}

func TestShakeOffsetIsBoundedAndFadesFast(t *testing.T) {
	t.Parallel()

	if dx, dy := shakeOffset(0, 17, 2); dx != 0 || dy != 0 {
		t.Errorf("no shake gave an offset of (%v, %v)", dx, dy)
	}
	biggest := func(strength float64) float64 {
		most := 0.0
		for tick := range 200 {
			dx, dy := shakeOffset(strength, tick, 2)
			most = max(most, math.Abs(dx), math.Abs(dy))
		}
		return most
	}
	if full := biggest(1); full > 14+1e-9 || full < 10 {
		t.Errorf("full shake wobbles up to %.1f px, want about 14 at unit 2", full)
	}
	if half := biggest(0.5); half > biggest(1)*0.3 {
		t.Errorf("half shake still wobbles %.1f px: it should die away faster than linearly", half)
	}
}

func TestFlamesAndSmokeAreSmallCountsOfTheRightKind(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.flames(100, 200)
	shower.smoke(100, 200)
	counts := map[sparkKind]int{}
	for _, p := range shower.sparks {
		counts[p.kind]++
		if math.Hypot(p.x-100, p.y-200) > 6 {
			t.Errorf("%v starts %.1f px from the car", p.kind, math.Hypot(p.x-100, p.y-200))
		}
	}
	if counts[kindFlame] != 2 || counts[kindSmoke] != 1 || len(shower.flashes) != 0 || len(shower.rings) != 0 {
		t.Errorf("flames %d smoke %d flashes %d rings %d, want 2, 1, 0 and 0", counts[kindFlame], counts[kindSmoke], len(shower.flashes), len(shower.rings))
	}
}

func TestExplosionHasEveryPart(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	shower.explosion(300, 400)
	counts := map[sparkKind]int{}
	for _, p := range shower.sparks {
		counts[p.kind]++
		if p.x != 300 || p.y != 400 {
			t.Fatalf("%v starts at (%v, %v), want the centre of the blast", p.kind, p.x, p.y)
		}
	}
	if counts[kindFlame] != 50 || counts[kindSmoke] != 24 || counts[kindDebris] != 26 || counts[kindSpark] != 20 {
		t.Errorf("explosion made %v", counts)
	}
	if len(shower.flashes) != 1 || !shower.flashes[0].blast || shower.flashes[0].maxLife != blastFlashSeconds {
		t.Errorf("flashes %+v, want one blast flash", shower.flashes)
	}
	if len(shower.rings) != 1 {
		t.Errorf("%d shockwaves, want 1", len(shower.rings))
	}

	for range int(0.5 * drive.TicksPerSecond) {
		shower.step()
	}
	if len(shower.flashes) != 0 || len(shower.rings) != 0 {
		t.Error("the flash and shockwave should be over within half a second")
	}
	if len(shower.sparks) == 0 {
		t.Fatal("everything vanished in half a second; the smoke should linger")
	}
	for range 4 * drive.TicksPerSecond {
		shower.step()
	}
	if len(shower.sparks) != 0 {
		t.Errorf("%d particles still alive four seconds after the blast", len(shower.sparks))
	}
}

func TestSmokeDriftsOnTheWindAndFlamesFlicker(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	for range 40 {
		shower.smoke(0, 0)
	}
	for range drive.TicksPerSecond / 2 {
		shower.step()
	}
	mean := 0.0
	for _, p := range shower.sparks {
		mean += p.x
	}
	if mean/float64(len(shower.sparks)) <= 0 {
		t.Error("smoke should drift east on the wind")
	}

	shower = newSparkShower()
	for range 30 {
		shower.emit(kindFlame, 0, 0, 0, 0, 0.9, 0.9)
	}
	for range 20 {
		shower.step()
	}
	moved := 0
	for _, p := range shower.sparks {
		if math.Hypot(p.vx, p.vy) > 0 {
			moved++
		}
	}
	if moved == 0 {
		t.Error("flames that started at rest never flickered")
	}
}

func TestFireNeverFloodsTheParticleBudget(t *testing.T) {
	t.Parallel()

	shower := newSparkShower()
	for range 40 {
		shower.explosion(0, 0)
	}
	if len(shower.sparks) > sparkCap {
		t.Fatalf("%d particles, want at most %d", len(shower.sparks), sparkCap)
	}
}

func TestFlameColourCoolsAsItDies(t *testing.T) {
	t.Parallel()

	_, hotG, hotB := flameColour(1)
	_, midG, midB := flameColour(0.5)
	_, coldG, coldB := flameColour(0.1)
	if !(hotG > midG && midG > coldG && hotB > midB && midB > coldB) {
		t.Errorf("flame should go from yellow-white to orange to red: g %v %v %v, b %v %v %v", hotG, midG, coldG, hotB, midB, coldB)
	}
}

func TestEngineBarReadings(t *testing.T) {
	t.Parallel()

	cases := map[float64]int{drive.MaxHealth: 10, 0: 0, 1: 1, 55: 6, 100.5: 10, -5: 0}
	for health, want := range cases {
		if got := engineSegments(health); got != want {
			t.Errorf("engineSegments(%v) = %d, want %d", health, got, want)
		}
	}
	if engineColour(90) != menuTeal || engineColour(45) != menuAmber || engineColour(10) != menuPink {
		t.Error("the engine bar should run from teal through amber to pink as health falls")
	}
}

func TestShockwaveRingIsAsBigAsTheBlastThatFloorsPeople(t *testing.T) {
	t.Parallel()

	if ringReach != drive.ShockRadius {
		t.Errorf("the ring reaches %v but people are thrown down within %v: what is drawn should match what happens", ringReach, drive.ShockRadius)
	}
}
