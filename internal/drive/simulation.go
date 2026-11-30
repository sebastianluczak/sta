// Package drive models the city and car without a window or input device.
package drive

import (
	"math"
	"math/rand/v2"
)

const (
	Width          = 384 * 1.5
	Height         = 256 * 1.5
	TicksPerSecond = 60
	// MaxSpeed is the top forward speed in pixels per second.
	MaxSpeed = 130

	stepSeconds = 1.0 / TicksPerSecond
	carRadius   = 9
	maxReverse  = 55
	accel       = 125
	brake       = 245
	drag        = 65
	turnRate    = 3.8
	// impactMinSpeed is how fast the car must be going for a collision to count as an impact.
	impactMinSpeed = 25.0
)

// Input describes the driver's controls for one tick.
type Input struct {
	Throttle int // -1 brakes or reverses, 1 drives forward.
	Steer    int // -1 turns left, 1 turns right.
	// Use gets out of the car, or into the nearest one. While on foot, Throttle and Steer walk north/south and east/west.
	Use bool
	// On foot: Fire pulls the trigger, NextWeapon cycles through the weapons owned and Select picks one directly.
	Fire       bool
	NextWeapon bool
	Select     Weapon
}

// Impact is a collision the player's car just had: where its bumper met the obstacle, the direction it was
// travelling and how fast.
type Impact struct {
	X, Y       float64
	DirX, DirY float64
	Speed      float64
}

// Car is the current pose and signed speed, in pixels, radians and pixels per second.
type Car struct {
	X, Y      float64
	Angle     float64
	Speed     float64
	IsBraking bool
}

// Simulation holds the world geometry, the free-roaming car and everyone else in the city.
type Simulation struct {
	city   City
	car    Car
	peds   []Pedestrian
	struck int
	rng    *rand.Rand

	roads      roadGraph
	traffic    []trafficCar
	vehicles   []Vehicle // The moving cars, as published by Traffic.
	parked     []Vehicle
	boxOwner   []int // The traffic car holding each intersection, or -1.
	trafficRng *rand.Rand
	impacts    []Impact
	spills     []Spill

	onFoot    bool
	walker    Walker
	carModel  int // Body style and paint of the car the player drives.
	carColour int
	splashes  []Splash
	laneEdges [][2]int // Every directed street the traffic can drive along.

	explosions    []Explosion
	coins         int // The player's wallet.
	earned        int // Coins earned in this life, spent or not.
	chain         int // Earnings so far in the current combo.
	comboLeft     float64
	payouts       []Payout
	purchases     []Purchase
	repairs       []Repair
	heals         []Heal
	said          []Said
	crowds        map[int][]Occupant   // The people in each building the player has been in, as they are now.
	alarms        map[int]*alarm       // How frightened each of those crowds is.
	leftAt        map[int]float64      // When the player last walked out of each building.
	lastInside    int                  // The building the player was in on the last tick, or -1.
	clock         float64              // Seconds since the game began, for the people in buildings.
	talks         int                  // Chats had, so the same person says something new each time.
	loot          []Loot               // What the player is carrying.
	looted        map[int]map[int]bool // For each interior, which loot crates have been emptied.
	daytime       bool                 // Whether the warehouses have their day shift of guards on.
	mission       *Mission             // The job the player has taken.
	missionEvents []MissionEvent
	missionRng    *rand.Rand
	ringBooth     int     // The telephone booth that is ringing, or -1.
	ringLeft      float64 // Seconds before it stops.
	nextRing      float64 // Seconds until the next call.
	passed        int     // Missions passed this game.
	driveMission  bool    // The player is driving the car a job is about.
	npcRng        *rand.Rand
	repairLeft    float64 // Seconds of work left on the car in the repair bay.
	spillCount    int     // Pools of drink ever spilled, so each gets its own shape.
	carSink       float64 // How far under the sea the player's car has gone.
	drownFor      float64 // How close the player on foot is to drowning.
	deathCause    DeathCause
	deathSpill    bool // The player's own drink has been spilled for dying on foot.

	owned       [weaponKinds]bool
	ammo        [weaponKinds]int
	weapon      Weapon
	cooldown    float64
	triggerHeld bool
	shots       []Shot
	bullets     []Bullet
	bulletHits  []BulletHit
	combatRng   *rand.Rand
	hp          float64

	heat, unseen float64
	spotted      bool // The police have found the player since the heat went up.
	copsSee      bool
	cops         []Cop
	copDist      []int
	copTarget    int
	dispatchTick int
	standDownFor float64
	arrest       float64
	busted       bool
	bustedFor    float64
	carDamage    float64 // How worn the player's car is.
	carFire      float64 // Seconds it has been burning.
	wasted       bool
	wastedFor    float64
}

// New places the car on a street near the middle of the city.
func New() *Simulation {
	s := &Simulation{city: newCity(), daytime: true, missionRng: rand.New(rand.NewPCG(5150, 5150))}
	s.roads = newRoadGraph(s.city)
	for a, around := range s.roads.next {
		for _, b := range around {
			if b >= 0 {
				s.laneEdges = append(s.laneEdges, [2]int{a, b})
			}
		}
	}
	s.Reset()
	return s
}

// Reset returns to the spawn point and repopulates the sidewalks, the streets and the car parks.
func (s *Simulation) Reset() {
	s.car = Car{X: 384, Y: 2*blockPitch + roadWidth/2}
	s.onFoot = false
	s.walker = Walker{}
	s.carModel, s.carColour = PlayerModel, PlayerColour
	s.carDamage, s.carFire = 0, 0
	s.wasted, s.wastedFor = false, 0
	s.endCombo()
	s.payouts = s.payouts[:0]
	s.purchases, s.repairs = s.purchases[:0], s.repairs[:0]
	s.heals, s.said, s.crowds, s.talks = s.heals[:0], s.said[:0], nil, 0
	s.alarms, s.leftAt, s.lastInside = nil, map[int]float64{}, -1
	s.loot, s.looted = nil, nil
	s.mission, s.ringBooth, s.driveMission = nil, -1, false
	s.nextRing = firstRingMin + (firstRingMax-firstRingMin)*s.missionRng.Float64()
	s.npcRng = rand.New(rand.NewPCG(88, 88))
	s.repairLeft = 0
	s.hp = MaxHP
	s.spillCount, s.deathSpill = 0, false
	s.carSink, s.drownFor, s.deathCause = 0, 0, DeathOther
	s.heat, s.unseen, s.copsSee, s.spotted = 0, 0, false, false
	s.cops, s.copDist, s.copTarget = s.cops[:0], nil, -1
	s.dispatchTick, s.standDownFor = 0, 0
	s.arrest, s.busted, s.bustedFor = 0, false, 0
	s.bullets, s.bulletHits, s.shots = s.bullets[:0], s.bulletHits[:0], s.shots[:0]
	s.cooldown, s.triggerHeld = 0, false
	s.combatRng = rand.New(rand.NewPCG(77, 77))
	s.rng = rand.New(rand.NewPCG(pedSeed, pedSeed))
	s.peds = spawnPedestrians(s.city, s.rng)
	s.struck = 0
	s.spills = s.spills[:0]

	s.trafficRng = rand.New(rand.NewPCG(trafficSeed, trafficSeed))
	s.boxOwner = make([]int, len(s.roads.pos))
	for i := range s.boxOwner {
		s.boxOwner[i] = -1
	}
	s.parkCars(s.trafficRng)
	s.spawnTraffic()
}

// Impacts returns the collisions of the latest Step. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Impacts() []Impact { return s.impacts }

// City returns the geometry shared by driving and drawing.
func (s *Simulation) City() City { return s.city }

// Car returns the current pose for drawing.
func (s *Simulation) Car() Car { return s.car }

// Step advances one fixed tick of driving or walking, collision detection, pedestrians and traffic.
func (s *Simulation) Step(input Input) {
	s.impacts = s.impacts[:0]
	s.splashes = s.splashes[:0]
	s.explosions = s.explosions[:0]
	s.payouts = s.payouts[:0]
	s.purchases, s.repairs, s.heals = s.purchases[:0], s.repairs[:0], s.heals[:0]
	s.missionEvents = s.missionEvents[:0]
	s.shots, s.bulletHits = s.shots[:0], s.bulletHits[:0]
	if s.wasted || s.busted || s.repairLeft > 0 {
		input = Input{} // Dead, arrested, or held in the repair bay.
	}
	if s.busted {
		s.bustedFor += stepSeconds
	}
	if s.wasted {
		s.wastedFor += stepSeconds
	}
	if s.repairLeft > 0 {
		s.car.Speed = 0
	}
	s.ensureCrowd()
	if input.Use && s.onFoot {
		if act, ok := s.Interaction(); ok && act.Kind != InteractShop {
			s.interact(act)
			input.Use = false
		}
	}
	if input.Use {
		if s.onFoot {
			s.getIn()
		} else {
			s.getOut()
		}
	}
	s.stepWeapons(input)
	if s.onFoot {
		s.stepWalker(input)
	} else {
		s.driveCar(input)
	}
	s.stepOccupants()
	s.stepSaid()
	s.stepPedestrians()
	for i := range s.spills {
		s.spills[i].Age += stepSeconds
	}
	s.stepTraffic()
	s.stepRepair()
	s.stepSea()
	s.stepDamage()
	s.stepCombo()
	s.stepBullets()
	s.stepPolice()
	s.stepWanted()
	s.stepMissions()
	if s.wasted && s.onFoot && !s.deathSpill && !s.city.InSea(s.walker.X, s.walker.Y) {
		s.deathSpill = true
		s.spillDrink(s.walker.X, s.walker.Y, s.walker.Heading+math.Pi)
	}
}

// driveCar moves the player's car one tick, stopping it dead against anything solid.
func (s *Simulation) driveCar(input Input) {
	next := s.car
	throttle := input.Throttle
	inSea := s.city.InSea(s.car.X, s.car.Y)
	if s.carDamage >= MaxHealth || inSea {
		throttle = 0 // The engine is dead, or drowned.
	}
	top := topSpeed(s.CarHealth())
	onSand := s.onSand()
	if onSand {
		top *= sandShare
	}
	next.IsBraking = next.Speed*float64(throttle) < 0
	next.Speed = updateSpeed(next.Speed, throttle, top)
	switch {
	case inSea:
		next.Speed = math.Copysign(math.Max(0, math.Abs(next.Speed)-seaDrag*stepSeconds), next.Speed)
	case onSand && throttle == 0:
		next.Speed = math.Copysign(math.Max(0, math.Abs(next.Speed)-sandDrag*stepSeconds), next.Speed)
	case onSand && math.Abs(next.Speed) > top:
		next.Speed = math.Copysign(top, next.Speed) // Driving onto sand from a road at speed: the sand grabs the car.
	}
	steer := clamp(float64(input.Steer), -1, 1)
	steerStrength := clamp(next.Speed/45, -1, 1)
	next.Angle = math.Remainder(next.Angle+steer*steerStrength*turnRate*stepSeconds, 2*math.Pi)
	sin, cos := math.Sincos(next.Angle)
	next.X += cos * next.Speed * stepSeconds
	next.Y += sin * next.Speed * stepSeconds
	var hit *Vehicle
	wall := !s.city.fits(next.X, next.Y) || s.city.boothBlocks(next.X, next.Y, carRadius)
	if !wall {
		hit = s.vehicleHitBy(s.car, next)
	}
	if wall || hit != nil {
		if amount := crashDamage(math.Abs(next.Speed)); amount > 0 {
			s.damagePlayerCar(amount)
			s.hurtVIP(amount * vipCrashShare)
			if hit != nil {
				damage(hit, amount*victimShare)
				if !hit.Mob { // Nobody calls the police about a crash with the mob.
					s.commit(CrimeCrash)
				}
			}
		}
		if math.Abs(next.Speed) >= impactMinSpeed {
			dirX, dirY := math.Copysign(math.Cos(s.car.Angle), next.Speed), math.Copysign(math.Sin(s.car.Angle), next.Speed)
			impact := Impact{
				X: s.car.X + dirX*vehicleLength/2, Y: s.car.Y + dirY*vehicleLength/2,
				DirX: dirX, DirY: dirY,
				Speed: math.Abs(next.Speed),
			}
			s.impacts = append(s.impacts, impact)
			if hit != nil && !hit.Mob {
				s.award(PayoutCrash, crashPayout(impact.Speed), impact.X, impact.Y)
			}
		}
		next.X, next.Y, next.Angle = s.car.X, s.car.Y, s.car.Angle
		next.Speed = 0
	}
	s.car = next
}

func updateSpeed(speed float64, throttle int, top float64) float64 {
	if throttle == 0 {
		return math.Copysign(max(0, math.Abs(speed)-drag*stepSeconds), speed)
	}

	direction := clamp(float64(throttle), -1, 1)
	if speed*direction < 0 {
		return math.Copysign(max(0, math.Abs(speed)-brake*stepSeconds), speed)
	}
	return clamp(speed+direction*accel*stepSeconds, -maxReverse, top)
}

func clamp(value, low, high float64) float64 {
	return min(high, max(low, value))
}
