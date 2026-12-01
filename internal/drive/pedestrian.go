package drive

import (
	"math"
	"math/rand/v2"
)

const (
	// PedLooks is the number of distinct pedestrian outfits.
	PedLooks = 6

	pedRadius      = 3
	pedCount       = 220
	pedSeed        = 1990
	pedHitSpeed    = 8.0  // The car must be at least this fast to knock someone down.
	pedPanicSpeed  = 20.0 // A car at least this fast scares pedestrians nearby.
	pedPanicRadius = 80.0
	pedRunFactor   = 2.6
	pedCrossChance = 0.3 // Chance to cross a street when a corner offers both.
	pedDownSeconds = 3.0
	pedFleeSeconds = 2.5
	pedKnockback   = 0.08 // Pixels thrown per pixel/second of car speed.
	pedFleeMargin  = 4.0
	maxSpills      = 64 // The oldest pool dries up once there are more than this.
)

// PedState is what a pedestrian is doing right now.
type PedState int

const (
	PedWalking PedState = iota + 1
	PedFleeing
	PedDown
)

// Pedestrian is someone on the sidewalk, in pixels and radians. Stride is the distance walked, for animating steps.
type Pedestrian struct {
	X, Y    float64
	Heading float64
	Stride  float64
	State   PedState
	Look    int // Outfit, from 0 to PedLooks-1.
	// Sunbathing is lying on a towel on the beach, going nowhere until something frightens them.
	Sunbathing bool
	// Still is someone who holds their spot on the sidewalk, going nowhere unless a car scares them off: the gang
	// leaders the story sends the player to.
	Still bool
	// Target is the person a job wants knocked down.
	Target bool
	// Escort is a witness waiting by the street for a lift, safe from traffic and gunfire until they are picked up.
	Escort bool
	// StoryTag is set for someone the story is about, so the game can point the player at them.
	StoryTag StoryTag

	speed    float64
	from, to int     // Sidewalk graph nodes the pedestrian is walking between.
	timer    float64 // Seconds left lying down or running away.
}

// Spill is a pool of strawberry drink left where a pedestrian was knocked down.
type Spill struct {
	X, Y  float64
	Angle float64 // The way the car was heading; the pool streaks along it.
	Seed  float64 // Gives every pool its own shape.
	Age   float64 // Seconds since it was spilled.
}

// Spills returns the pools on the street, oldest first. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Spills() []Spill { return s.spills }

// spillDrink leaves a pool of strawberry drink where someone has just gone down, and flings a few drops. angle is the
// way the blow came: the pool streaks along it. Everything that knocks anyone over comes through here.
func (s *Simulation) spillDrink(x, y, angle float64) {
	s.spillCount++
	s.spills = append(s.spills, Spill{
		X: x, Y: y,
		Angle: angle,
		Seed:  float64(s.spillCount)*17.3 + math.Mod(x*0.37+y*0.11, 10),
	})
	if extra := len(s.spills) - maxSpills; extra > 0 {
		s.spills = s.spills[extra:]
	}
	s.splashes = append(s.splashes, Splash{X: x, Y: y})
}

// Pedestrians returns the people on the street. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Pedestrians() []Pedestrian { return s.peds }

// Struck returns how many times the car has knocked someone down since the last reset.
func (s *Simulation) Struck() int { return s.struck }

// spawnPedestrians places pedestrians at random points along the sidewalk graph, heading for a neighbouring node.
func spawnPedestrians(city City, rng *rand.Rand) []Pedestrian {
	walkable := []int{}
	for i, node := range city.Nodes {
		if len(node.Links) > 0 {
			walkable = append(walkable, i)
		}
	}
	peds := make([]Pedestrian, 0, pedCount)
	for range pedCount {
		from := walkable[rng.IntN(len(walkable))]
		links := city.Nodes[from].Links
		to := links[rng.IntN(len(links))].To
		start, end := city.Nodes[from].Pos, city.Nodes[to].Pos
		t := rng.Float64()
		peds = append(peds, Pedestrian{
			X:       float64(start.X) + t*float64(end.X-start.X),
			Y:       float64(start.Y) + t*float64(end.Y-start.Y),
			Heading: math.Atan2(float64(end.Y-start.Y), float64(end.X-start.X)),
			State:   PedWalking,
			Look:    rng.IntN(PedLooks),
			speed:   14 + 12*rng.Float64(),
			from:    from,
			to:      to,
		})
	}
	return append(peds, beachPeople(city, rng)...)
}

// beachPeople puts some extra people strolling along the beach and a sunbather on most of the towels.
func beachPeople(city City, rng *rand.Rand) []Pedestrian {
	var shore []int
	for i := 4 * len(city.Blocks); i < len(city.Nodes); i++ {
		if len(city.Nodes[i].Links) > 0 {
			shore = append(shore, i)
		}
	}
	if len(shore) == 0 {
		return nil
	}
	var people []Pedestrian
	for range beachWalkers {
		from := shore[rng.IntN(len(shore))]
		links := city.Nodes[from].Links
		to := links[rng.IntN(len(links))].To
		start, end := city.Nodes[from].Pos, city.Nodes[to].Pos
		t := rng.Float64()
		people = append(people, Pedestrian{
			X:       float64(start.X) + t*float64(end.X-start.X),
			Y:       float64(start.Y) + t*float64(end.Y-start.Y),
			Heading: math.Atan2(float64(end.Y-start.Y), float64(end.X-start.X)),
			State:   PedWalking,
			Look:    rng.IntN(PedLooks),
			speed:   10 + 10*rng.Float64(),
			from:    from,
			to:      to,
		})
	}
	for _, towel := range city.Towels {
		if rng.Float64() >= sunbatherOdds {
			continue
		}
		from, best := shore[0], math.Inf(1)
		for _, node := range shore {
			pos := city.Nodes[node].Pos
			if d := math.Hypot(float64(pos.X)-towel.X, float64(pos.Y)-towel.Y); d < best {
				from, best = node, d
			}
		}
		people = append(people, Pedestrian{
			X: towel.X, Y: towel.Y,
			Heading:    towel.Angle,
			State:      PedWalking,
			Look:       rng.IntN(PedLooks),
			speed:      14 + 12*rng.Float64(),
			from:       from,
			to:         city.Nodes[from].Links[0].To,
			Sunbathing: true,
		})
	}
	return people
}

func (s *Simulation) stepPedestrians() {
	carSpeed := s.car.Pace()
	for i := range s.peds {
		ped := &s.peds[i]
		if ped.Escort {
			continue // Waiting for a lift: nothing touches them.
		}
		if ped.State == PedDown {
			ped.timer -= stepSeconds
			if ped.timer <= 0 {
				ped.State, ped.timer = PedFleeing, pedFleeSeconds
			}
			continue
		}

		dx, dy := ped.X-s.car.X, ped.Y-s.car.Y
		distance := dx*dx + dy*dy
		if carSpeed > pedHitSpeed && distance < (carRadius+pedRadius)*(carRadius+pedRadius) {
			s.knockDown(ped)
			continue
		}
		scared := carSpeed > pedPanicSpeed && distance < pedPanicRadius*pedPanicRadius
		if ped.Sunbathing {
			if ped.State == PedWalking && !scared {
				continue // Still lying there.
			}
			ped.Sunbathing = false // Frightened: up and running.
		}
		if ped.Still && ped.State == PedWalking && !scared {
			continue // Holding their spot until something frightens them off.
		}
		s.walk(ped, scared)
	}
}

// knockDown throws the pedestrian ahead of the car until something solid is in the way.
func (s *Simulation) knockDown(ped *Pedestrian) {
	ped.State, ped.timer = PedDown, pedDownSeconds
	ped.Heading = s.rng.Float64() * 2 * math.Pi
	s.struck++

	cos, sin := s.car.travel()
	defer func() {
		s.spillDrink(ped.X, ped.Y, math.Atan2(sin, cos))
		s.award(PayoutHit, hitPayout, ped.X, ped.Y)
		s.commit(CrimeHit)
	}()
	for range int(s.car.Pace() * pedKnockback) {
		x, y := ped.X+cos, ped.Y+sin
		if !s.city.clearFor(x, y, pedRadius) {
			return
		}
		ped.X, ped.Y = x, y
	}
}

func (s *Simulation) walk(ped *Pedestrian, isScared bool) {
	switch {
	case isScared:
		ped.State, ped.timer = PedFleeing, pedFleeSeconds
	case ped.State == PedFleeing:
		ped.timer -= stepSeconds
		if ped.timer <= 0 {
			ped.State = PedWalking
		}
	}
	if isScared && s.carDistance(ped.from) > s.carDistance(ped.to)+pedFleeMargin {
		ped.from, ped.to = ped.to, ped.from
	}

	target := s.city.Nodes[ped.to].Pos
	dx, dy := float64(target.X)-ped.X, float64(target.Y)-ped.Y
	remaining := math.Hypot(dx, dy)
	speed := ped.speed
	if ped.State == PedFleeing {
		speed *= pedRunFactor
	}
	step := speed * stepSeconds
	if remaining <= step {
		ped.X, ped.Y = float64(target.X), float64(target.Y)
		ped.Stride += remaining
		s.chooseNext(ped, isScared)
		return
	}
	ped.X += dx / remaining * step
	ped.Y += dy / remaining * step
	ped.Heading = math.Atan2(dy, dx)
	ped.Stride += step
}

// chooseNext picks where to go from the node just reached: onward along the sidewalk, sometimes across the street,
// away from the car when scared, and back only from a dead end.
func (s *Simulation) chooseNext(ped *Pedestrian, isScared bool) {
	walks, crossings := []int{}, []int{}
	for _, link := range s.city.Nodes[ped.to].Links {
		switch {
		case link.To == ped.from:
		case link.IsCrossing:
			crossings = append(crossings, link.To)
		default:
			walks = append(walks, link.To)
		}
	}
	options := walks
	if len(walks) == 0 || len(crossings) > 0 && s.rng.Float64() < pedCrossChance {
		options = crossings
	}
	if len(options) == 0 {
		options = []int{ped.from}
	}

	next := options[s.rng.IntN(len(options))]
	if isScared {
		options = append(options, crossings...)
		for _, option := range options {
			if s.carDistance(option) > s.carDistance(next) {
				next = option
			}
		}
	}
	ped.from, ped.to = ped.to, next
}

func (s *Simulation) carDistance(node int) float64 {
	pos := s.city.Nodes[node].Pos
	return math.Hypot(float64(pos.X)-s.car.X, float64(pos.Y)-s.car.Y)
}
