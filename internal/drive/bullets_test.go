package drive

import (
	"math"
	"testing"
)

func TestBulletsFlyStraightAndDropAtTheirReach(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.spawnBullet(500, 500, 0, 300, 10, 100, false)
	s.Step(Input{})
	b := s.Bullets()[0]
	if math.Abs(b.X-505) > 1e-6 || math.Abs(b.Y-500) > 1e-6 {
		t.Errorf("a 300 px/s bullet is at (%.2f, %.2f) after a tick, want x=505", b.X, b.Y)
	}
	for range TicksPerSecond {
		s.Step(Input{})
	}
	if len(s.Bullets()) != 0 {
		t.Error("a bullet kept flying past its reach")
	}
}

func TestBulletsStopAtBuildings(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	var building = s.city.Blocks[0].Buildings
	for _, block := range s.city.Blocks {
		if len(block.Buildings) > 0 {
			building = block.Buildings
			break
		}
	}
	wall := building[0]
	y := float64(wall.Min.Y + wall.Dy()/2)
	s.spawnBullet(float64(wall.Min.X)-20, y, 0, 400, 10, 500, false)
	var hits []BulletHit
	for range 20 {
		s.Step(Input{})
		hits = append(hits, s.BulletHits()...)
	}
	if len(hits) != 1 || hits[0].Surface != SurfaceWall {
		t.Fatalf("hits %+v, want one wall hit", hits)
	}
	if hits[0].X < float64(wall.Min.X)-1 || hits[0].X > float64(wall.Min.X)+bulletStep+1 {
		t.Errorf("the bullet stopped at x=%.1f, want at the wall's face (%d)", hits[0].X, wall.Min.X)
	}
	if len(s.Bullets()) != 0 {
		t.Error("the bullet carried on through the wall")
	}
}

func TestShootingABystanderKnocksThemDownAndIsACrime(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponSMG, 30, 500, 500, 0)
	s.peds = []Pedestrian{{X: 540, Y: 500, State: PedWalking}}
	var hits []BulletHit
	for range 30 {
		s.Step(Input{Fire: true})
		hits = append(hits, s.BulletHits()...)
	}
	if s.peds[0].State != PedDown && s.peds[0].State != PedFleeing {
		t.Errorf("the bystander is %v, want knocked down", s.peds[0].State)
	}
	if len(hits) == 0 || hits[0].Surface != SurfacePerson {
		t.Errorf("hits %+v, want the first to be a person", hits)
	}
	if s.Wanted().Heat < crimeHeat[CrimeShootPed] {
		t.Errorf("heat %.0f, want at least %v for shooting a bystander", s.Wanted().Heat, crimeHeat[CrimeShootPed])
	}
	if s.Coins() != 0 {
		t.Errorf("shooting someone earned %d coins: only crashing, running people over and carjacking pay", s.Coins())
	}
}

func TestFastBulletsCannotSlipThroughAPerson(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponSMG, 10, 500, 500, 0)
	s.peds = []Pedestrian{{X: 530, Y: 500, State: PedWalking}}
	for range 5 {
		s.Step(Input{Fire: true})
	}
	if s.peds[0].State != PedDown {
		t.Errorf("a pedestrian 24 px in front of an SMG is %v; the rounds should not tunnel", s.peds[0].State)
	}
}

func TestBulletsDamageCarsLessThanTheyWouldPeople(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.parked = []Vehicle{{X: 560, Y: 500}}
	s.spawnBullet(520, 500, 0, 400, 40, 200, false)
	var hits []BulletHit
	for range 10 {
		s.Step(Input{})
		hits = append(hits, s.BulletHits()...)
	}
	if want := 40 * carDamageShare; math.Abs(s.parked[0].Damage-want) > 1e-9 {
		t.Errorf("car damage %.1f, want %.1f", s.parked[0].Damage, want)
	}
	if len(hits) != 1 || hits[0].Surface != SurfaceCar {
		t.Errorf("hits %+v, want one car hit", hits)
	}
}

func TestShootingACarDownWrecksIt(t *testing.T) {
	t.Parallel()

	s := New()
	armed(s, WeaponSMG, 200, 500, 500, 0)
	s.parked = []Vehicle{{X: 540, Y: 500}}
	for range 5 * TicksPerSecond {
		s.Step(Input{Fire: true})
		if s.parked[0].Damage >= MaxHealth {
			break
		}
	}
	if s.parked[0].Damage < MaxHealth {
		t.Fatalf("a car took %.0f damage from five seconds of SMG fire", s.parked[0].Damage)
	}
	s.Step(Input{})
	if !s.parked[0].Burning() {
		t.Error("a car shot to pieces should catch fire")
	}
}

func TestPoliceRoundsHurtThePlayerOnFootAndKillEventually(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(500, 500)
	s.spawnBullet(480, 500, 0, 360, copDamage, 100, true)
	for range 10 {
		s.Step(Input{})
	}
	if want := MaxHP - copDamage; math.Abs(s.HP()-want) > 1e-9 {
		t.Fatalf("HP %.1f after one round, want %.1f", s.HP(), want)
	}
	for range 20 {
		s.spawnBullet(480, 500, 0, 360, copDamage, 100, true)
		s.ticks(0.2)
	}
	if wasted, _ := s.Wasted(); !wasted || s.HP() != 0 {
		t.Errorf("wasted %v with %.0f HP after a long volley", wasted, s.HP())
	}
}

func TestPoliceRoundsIgnorePoliceCarsAndBystanders(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.standing(900, 900)
	s.parked = []Vehicle{{X: 540, Y: 500, Cop: true}}
	s.peds = []Pedestrian{{X: 580, Y: 500, State: PedWalking}}
	s.spawnBullet(500, 500, 0, 400, copDamage, 200, true)
	s.ticks(0.5)
	if s.parked[0].Damage != 0 {
		t.Error("police shot their own car")
	}
	if s.peds[0].State != PedWalking {
		t.Error("police rounds should pass over bystanders")
	}
}

func TestPoliceRoundsDamageThePlayersCar(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.car = Car{X: 540, Y: 500}
	s.spawnBullet(500, 500, 0, 400, 20, 200, true)
	s.ticks(0.3)
	if want := 20 * carDamageShare; math.Abs(s.carDamage-want) > 1e-9 {
		t.Errorf("player's car took %.1f, want %.1f", s.carDamage, want)
	}
}

func TestBulletsLeaveTheMapAlone(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.spawnBullet(float64(s.city.Playable.Min.X)+10, 500, math.Pi, 400, 10, 500, false)
	s.ticks(0.2)
	if len(s.Bullets()) != 0 {
		t.Error("a bullet flew off the edge of the world and kept going")
	}
}
