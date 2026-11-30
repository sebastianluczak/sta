package drive

import (
	"math"
	"testing"
)

const degrees = math.Pi / 180

// rollFor drives a car across open road for some seconds with the same controls, returning where it ends up, how much it
// turned in all (not wrapped), and the largest sideways speed on the way.
func rollFor(car Car, input Input, throttle int, seconds float64) (end Car, turned, peakSlide float64) {
	for range int(math.Round(seconds * TicksPerSecond)) {
		before := car.Angle
		car = roll(car, input, throttle, MaxSpeed, groundRoad)
		turned += math.Remainder(car.Angle-before, 2*math.Pi)
		peakSlide = max(peakSlide, math.Abs(car.Slide))
	}
	return car, turned, peakSlide
}

func TestCar_VelocityPaceAndTravel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		car          Car
		vx, vy, pace float64
	}{
		{"east", Car{Speed: 10}, 10, 0, 10},
		{"south", Car{Angle: math.Pi / 2, Speed: 10}, 0, 10, 10},
		{"reversing east", Car{Speed: -10}, -10, 0, 10},
		{"sliding to the right of an eastbound car", Car{Slide: 6}, 0, 6, 6},
		{"sliding to the right of a southbound car", Car{Angle: math.Pi / 2, Slide: 6}, -6, 0, 6},
		{"forward and sideways", Car{Speed: 3, Slide: 4}, 3, 4, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			vx, vy := tt.car.Velocity()
			if math.Abs(vx-tt.vx) > 1e-9 || math.Abs(vy-tt.vy) > 1e-9 {
				t.Errorf("Velocity() = (%.2f, %.2f), want (%.2f, %.2f)", vx, vy, tt.vx, tt.vy)
			}
			if got := tt.car.Pace(); math.Abs(got-tt.pace) > 1e-9 {
				t.Errorf("Pace() = %.2f, want %.2f", got, tt.pace)
			}
			dx, dy := tt.car.travel()
			if math.Abs(math.Hypot(dx, dy)-1) > 1e-9 {
				t.Errorf("travel() = (%.2f, %.2f), want a unit vector", dx, dy)
			}
		})
	}

	t.Run("a stopped car travels the way it points", func(t *testing.T) {
		t.Parallel()

		if dx, dy := (Car{Angle: math.Pi / 2}).travel(); math.Abs(dx) > 1e-9 || math.Abs(dy-1) > 1e-9 {
			t.Errorf("travel() = (%.2f, %.2f), want (0, 1)", dx, dy)
		}
	})
}

func TestRoll_OrdinaryTurnsDoNotSlide(t *testing.T) {
	t.Parallel()

	for _, speed := range []float64{20, 40, 70, 100, MaxSpeed} {
		for _, steer := range []int{-1, 1} {
			_, _, peakSlide := rollFor(Car{Speed: speed}, Input{Steer: steer}, 1, 3)
			if peakSlide >= skidSlide {
				t.Errorf("full lock at %.0f px/s, steer %d: slid at %.1f px/s, want grip", speed, steer, peakSlide)
			}
		}
	}
}

func TestRoll_FrontTyresWashOutAtSpeed(t *testing.T) {
	t.Parallel()

	turnedAt := func(speed float64) float64 {
		car := Car{Speed: speed}
		before := car.Angle
		car = roll(car, Input{Steer: 1}, 1, MaxSpeed, groundRoad)
		return math.Remainder(car.Angle-before, 2*math.Pi) / stepSeconds
	}
	if slow := turnedAt(60); math.Abs(slow-turnRate) > 1e-6 {
		t.Errorf("full lock at 60 px/s turns at %.2f rad/s, want the full %.2f", slow, turnRate)
	}
	fast := turnedAt(MaxSpeed)
	if fast >= turnRate {
		t.Errorf("full lock at top speed turns at %.2f rad/s, want less than %.2f: it should understeer", fast, turnRate)
	}
	if sideways := fast * MaxSpeed; sideways > frontGrip*1.01 {
		t.Errorf("full lock at top speed pulls %.0f px/s² sideways, more than the front tyres' %.0f", sideways, frontGrip)
	}
}

func TestRoll_NoSteeringStandingStill(t *testing.T) {
	t.Parallel()

	car, turned, _ := rollFor(Car{}, Input{Steer: 1, Handbrake: true}, 0, 1)
	if turned != 0 || car.X != 0 || car.Y != 0 {
		t.Errorf("a stopped car moved: %+v, turned %.2f", car, turned)
	}
}

func TestRoll_ReversingSteersTheOtherWay(t *testing.T) {
	t.Parallel()

	_, forward, _ := rollFor(Car{Speed: 40}, Input{Steer: 1}, 0, 0.3)
	_, backward, _ := rollFor(Car{Speed: -40}, Input{Steer: 1}, 0, 0.3)
	if forward <= 0 || backward >= 0 {
		t.Errorf("steering right turned %.2f going forward and %.2f reversing, want opposite signs", forward, backward)
	}
}

func TestRoll_HandbrakeFlicksTheTailOut(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		speed float64
		hold  float64 // Seconds the handbrake is up, with the wheel hard over.
		turn  float64 // At least this many degrees of turn by the time it is over.
	}{
		{"tap at city speed", 60, 0.25, 30},
		{"tap at top speed", MaxSpeed, 0.25, 30},
		{"long pull at top speed", MaxSpeed, 0.8, 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			car := Car{Speed: tt.speed}
			var turned float64
			var skidded bool
			for i := range 3 * TicksPerSecond {
				input := Input{}
				if float64(i)/TicksPerSecond < tt.hold {
					input = Input{Steer: 1, Handbrake: true}
				}
				before := car.Angle
				car = roll(car, input, 0, MaxSpeed, groundRoad)
				turned += math.Remainder(car.Angle-before, 2*math.Pi)
				skidded = skidded || car.Skidding()
				if i == 0 && !car.IsBraking {
					t.Error("the brake lights should come on with the handbrake")
				}
			}
			if !skidded {
				t.Error("the tyres never slid")
			}
			if turned/degrees < tt.turn {
				t.Errorf("turned %.0f degrees, want at least %.0f", turned/degrees, tt.turn)
			}
			if car.Skidding() {
				t.Errorf("still sliding at %.1f px/s two seconds after letting go", car.Slide)
			}
		})
	}
}

func TestRoll_HandbrakeKeepsSomeMomentum(t *testing.T) {
	t.Parallel()

	car, _, _ := rollFor(Car{Speed: MaxSpeed}, Input{Steer: 1, Handbrake: true}, 0, 0.25)
	car, _, _ = rollFor(car, Input{}, 0, 0.5)
	if car.Pace() < MaxSpeed*0.4 {
		t.Errorf("pace %.0f px/s after a handbrake tap from %d, want it to carry most of its speed through the slide", car.Pace(), MaxSpeed)
	}
	if car.Pace() >= MaxSpeed {
		t.Errorf("pace %.0f px/s, want the slide to cost some speed", car.Pace())
	}
}

func TestRoll_HandbrakeInAStraightLineStopsSlowerThanTheBrake(t *testing.T) {
	t.Parallel()

	stopDistance := func(input Input, throttle int) float64 {
		car := Car{Speed: MaxSpeed}
		for car.Speed > 0 {
			car = roll(car, input, throttle, MaxSpeed, groundRoad)
			if car.Slide != 0 {
				t.Fatalf("a straight stop slid sideways: %+v", car)
			}
		}
		return car.X
	}
	brake, handbrake := stopDistance(Input{}, -1), stopDistance(Input{Handbrake: true}, 0)
	if handbrake <= brake {
		t.Errorf("handbrake stop took %.0f px, brake %.0f: the handbrake should be the weaker of the two", handbrake, brake)
	}
}

func TestRoll_BrakingHardIntoACornerLoosensTheTail(t *testing.T) {
	t.Parallel()

	_, _, braking := rollFor(Car{Speed: MaxSpeed}, Input{Steer: 1}, -1, 0.6)
	_, _, coasting := rollFor(Car{Speed: MaxSpeed}, Input{Steer: 1}, 0, 0.6)
	if braking <= coasting {
		t.Errorf("slid %.1f px/s braking into the corner and %.1f coasting: braking should loosen the rear", braking, coasting)
	}
}

func TestRoll_LooseGroundLosesGrip(t *testing.T) {
	t.Parallel()

	yawOn := func(on ground) float64 {
		car := roll(Car{Speed: 70}, Input{Steer: 1}, 1, MaxSpeed, on)
		return car.Angle / stepSeconds
	}
	road, sand, sea := yawOn(groundRoad), yawOn(groundSand), yawOn(groundWater)
	if !(road > sand && sand > sea) {
		t.Errorf("turn rates on road, sand and in the sea = %.2f, %.2f, %.2f rad/s, want each less than the last", road, sand, sea)
	}
}

func TestSimulation_HandbrakeSlowsTheCar(t *testing.T) {
	t.Parallel()

	held, coasting := New(), New()
	held.car.Speed, coasting.car.Speed = 60, 60
	held.Step(Input{Handbrake: true})
	coasting.Step(Input{})
	if got := held.Car(); !got.IsBraking || got.Speed >= coasting.Car().Speed {
		t.Errorf("handbrake left the car at %+v, coasting at %+v: it should slow and show brake lights", got, coasting.Car())
	}
}

func TestSimulation_SlideIntoAWallIsAnImpact(t *testing.T) {
	t.Parallel()

	s := New()
	spawn := s.Car()
	kerb := spawn.Y
	for s.city.fits(spawn.X, kerb+1) {
		kerb++
	}
	// Facing along the street at the south kerb, and sliding sideways, towards it, fast.
	s.car = Car{X: spawn.X, Y: kerb - 1, Angle: 0, Slide: 100}
	var impact *Impact
	for range 4 * TicksPerSecond {
		s.Step(Input{})
		if hits := s.Impacts(); len(hits) > 0 {
			impact = &hits[0]
			break
		}
	}
	if impact == nil {
		t.Fatal("a car sliding sideways at 100 px/s never hit anything")
	}
	if impact.Speed < impactMinSpeed || impact.DirY <= 0 || math.Abs(impact.DirX) > 0.5 {
		t.Errorf("impact = %+v, want a hit towards the south at speed", *impact)
	}
	if car := s.Car(); car.Speed != 0 || car.Slide != 0 {
		t.Errorf("the car should stop dead against the wall: %+v", car)
	}
}

func TestCar_Skid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		car  Car
		want func(skid float64) bool
		desc string
	}{
		{"gripping", Car{Speed: MaxSpeed}, func(s float64) bool { return s == 0 }, "none"},
		{"a slight slide is below the marking threshold", Car{Speed: 100, Slide: skidSlide - 1}, func(s float64) bool { return s == 0 }, "none"},
		{"sliding either way marks the road", Car{Speed: 100, Slide: -(skidSlide + 20)}, func(s float64) bool { return s > 0 && s < 1 }, "some"},
		{"sliding hard screams", Car{Speed: 100, Slide: skidSlide + skidFull + 10}, func(s float64) bool { return s == 1 }, "full"},
		{"locked wheels on a moving car", Car{Speed: 100, Handbrake: true}, func(s float64) bool { return s > 0.5 }, "plenty"},
		{"locked wheels on a crawling car", Car{Speed: 10, Handbrake: true}, func(s float64) bool { return s == 0 }, "none"},
		{"locked wheels on a stopped car", Car{Handbrake: true}, func(s float64) bool { return s == 0 }, "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.car.Skid(); !tt.want(got) {
				t.Errorf("Skid() = %.2f, want %s", got, tt.desc)
			}
			if got, want := tt.car.Skidding(), tt.car.Skid() > 0; got != want {
				t.Errorf("Skidding() = %v with Skid() = %.2f", got, tt.car.Skid())
			}
		})
	}
}
