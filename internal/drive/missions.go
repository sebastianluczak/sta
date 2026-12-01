package drive

import (
	"fmt"
	"image"
	"math"
	"slices"
)

// MissionKind is what a mission asks of the player.
type MissionKind int

const (
	MissionWarehouse MissionKind = iota + 1 // Rob a warehouse and sell the goods to the fence.
	MissionTarget                           // Lay out a certain pedestrian.
	MissionCar                              // Steal a certain car and deliver it.
	MissionEscort                           // Drive a witness to a safe house with the mob on your tail.
	missionKinds
	MissionStory // A multi-stage job that unfolds over the city; never offered at random.
)

const (
	// A booth rings for ringSeconds, and only booths this far from the player are picked: one ringing across the city
	// is a call nobody hears.
	ringSeconds = 25.0
	ringNearMin = 120.0
	ringNearMax = 520.0
	// The first call comes soon after a game starts, and the next some time after each mission or missed call.
	firstRingMin, firstRingMax = 15.0, 40.0
	ringGapMin, ringGapMax     = 40.0, 100.0
	ringRetry                  = 8.0 // How long to wait to try again when no booth is near enough.

	dropRadius   = 20.0 // How close to the drop-off a stolen car must get...
	dropMaxSpeed = 40.0 // ...and how slowly it must be going.
)

// Mission is the job the player has taken, for the HUD.
type Mission struct {
	Kind      MissionKind
	Title     string
	Briefing  []string // What the caller said.
	Objective string   // What to do right now.
	Reward    int
	Left      float64 // Seconds before it fails.
	Progress  int     // For a warehouse job: the value of the goods sold so far.
	Goal      int     // And the value wanted.
	Escort    bool    // The job has a passenger, whose health is shown.
	Health    float64 // The passenger's health, from vipHealth down to zero.

	Stage int // For a story job: which step of the story it is on.

	dropoff image.Point // Where a stolen car goes, or the witness.
	aboard  bool        // The witness is in the car.
}

// MissionEventKind says what happened to a mission.
type MissionEventKind int

const (
	MissionStarted MissionEventKind = iota + 1
	MissionPassed
	MissionFailed
)

// MissionEvent is a mission starting or ending during the latest Step, for the game to announce.
type MissionEvent struct {
	Kind   MissionEventKind
	Title  string
	Reward int    // For a mission passed.
	Reason string // For a mission failed.
}

// MarkerKind is what a marker on the map points at.
type MarkerKind int

const (
	MarkerGoal   MarkerKind = iota + 1 // A place to go.
	MarkerTarget                       // A person or a car the mission is about.
	MarkerPhone                        // A telephone booth that is ringing.
)

// Marker is a point of interest to show the player: on the minimap and as an arrow on the screen.
type Marker struct {
	X, Y float64
	Kind MarkerKind
}

// Mission returns the job the player is on, if any.
func (s *Simulation) Mission() (Mission, bool) {
	if s.mission == nil {
		return Mission{}, false
	}
	return *s.mission, true
}

// MissionEvents returns the missions that began or ended during the latest Step. The slice is only valid until the next
// Step.
func (s *Simulation) MissionEvents() []MissionEvent { return s.missionEvents }

// MissionsPassed is how many missions the player has passed this game.
func (s *Simulation) MissionsPassed() int { return s.passed }

// Ringing reports which telephone booth is ringing, if one is.
func (s *Simulation) Ringing() (booth int, ok bool) { return s.ringBooth, s.ringBooth >= 0 }

func (s *Simulation) ringGap() float64 {
	return ringGapMin + (ringGapMax-ringGapMin)*s.missionRng.Float64()
}

// stepMissions rings the booths, and runs the job the player has taken.
func (s *Simulation) stepMissions() {
	if s.mission != nil {
		s.stepMission()
		return
	}
	if s.ringBooth >= 0 {
		if s.ringLeft -= stepSeconds; s.ringLeft <= 0 {
			s.ringBooth, s.nextRing = -1, s.ringGap()
			s.story.ringing = false
		}
		return
	}
	if s.wasted || s.busted {
		return
	}
	// Once three jobs are done, the story rings once, whatever the ordinary call timer is doing.
	if !s.story.seen && s.passed >= storyCallAfter {
		if s.ringStory() {
			return
		}
		s.nextRing = ringRetry
		return
	}
	if s.nextRing -= stepSeconds; s.nextRing > 0 {
		return
	}
	px, py := s.playerPos()
	var near []int
	for i, booth := range s.city.Booths {
		bx, by := booth.Centre()
		if d := math.Hypot(bx-px, by-py); d >= ringNearMin && d <= ringNearMax {
			near = append(near, i)
		}
	}
	if len(near) == 0 {
		s.nextRing = ringRetry
		return
	}
	s.ringBooth, s.ringLeft = near[s.missionRng.IntN(len(near))], ringSeconds
}

// ringStory rings a booth for the story's one call, if the player is near enough to hear one. It reports whether a
// booth is now ringing.
func (s *Simulation) ringStory() bool {
	px, py := s.playerPos()
	var near []int
	for i, booth := range s.city.Booths {
		bx, by := booth.Centre()
		if d := math.Hypot(bx-px, by-py); d >= ringNearMin && d <= ringNearMax {
			near = append(near, i)
		}
	}
	if len(near) == 0 {
		return false
	}
	s.ringBooth, s.ringLeft = near[s.missionRng.IntN(len(near))], ringSeconds
	s.story.ringing = true
	return true
}

// answerPhone picks up the ringing phone and gives the player a job.
func (s *Simulation) answerPhone() {
	booth := s.city.Booths[s.ringBooth]
	s.ringBooth = -1
	bx, by := booth.Centre()
	// The story's call is not a job of a kind: it opens the story instead of a random mission.
	if s.story.ringing {
		s.story.ringing = false
		s.startStoryMission()
		s.say(bx, by, storyCallLine, false)
		return
	}
	for _, k := range s.missionRng.Perm(int(missionKinds) - 1) {
		if m, ok := s.buildMission(MissionKind(k + 1)); ok {
			s.mission = m
			// Lines stack upwards, so the last is said first for the briefing to read from the top down.
			for _, line := range slices.Backward(m.Briefing) {
				s.say(bx, by, line, false)
			}
			s.missionEvents = append(s.missionEvents, MissionEvent{Kind: MissionStarted, Title: m.Title})
			return
		}
	}
}

// buildMission sets up a job of a kind, and reports false if the city cannot offer one just now.
func (s *Simulation) buildMission(kind MissionKind) (*Mission, bool) {
	switch kind {
	case MissionWarehouse:
		goal := 200 + 100*s.missionRng.IntN(4)
		return &Mission{
			Kind: kind, Title: "WAREHOUSE JOB", Reward: goal + 100, Left: 600, Goal: goal,
			Briefing: []string{"A BUYER WANTS " + fmt.Sprint(goal) + " WORTH OF GOODS.", "ROB A WAREHOUSE. SELL TO THE FENCE."},
		}, true
	case MissionTarget:
		return s.buildTargetMission()
	case MissionCar:
		return s.buildCarMission()
	case MissionEscort:
		return s.buildEscortMission()
	}
	return nil, false
}

func (s *Simulation) buildTargetMission() (*Mission, bool) {
	px, py := s.playerPos()
	var candidates []int
	for i, ped := range s.peds {
		d := math.Hypot(ped.X-px, ped.Y-py)
		if ped.State == PedWalking && !ped.Sunbathing && d >= 350 && d <= 900 {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return nil, false
	}
	s.peds[candidates[s.missionRng.IntN(len(candidates))]].Target = true
	return &Mission{
		Kind: MissionTarget, Title: "LAY HIM OUT", Reward: 250, Left: 420,
		Briefing: []string{"A MAN OWES THE BOSS A FAVOUR.", "FIND HIM. KNOCK HIM DOWN. NO QUESTIONS."},
	}, true
}

// dropoffPoint is where stolen cars are taken: the corridor between the two buildings of a warehouse lot, far enough
// from the car.
func (s *Simulation) dropoffPoint(from vec) (image.Point, bool) {
	var options []image.Point
	for _, block := range s.city.Blocks {
		if block.Kind != BlockWarehouse {
			continue
		}
		p := block.Lot.Min.Add(image.Pt(96, 120))
		if s.city.fits(float64(p.X), float64(p.Y)) && (vec{float64(p.X), float64(p.Y)}).sub(from).length() >= 700 {
			options = append(options, p)
		}
	}
	if len(options) == 0 {
		return image.Point{}, false
	}
	return options[s.missionRng.IntN(len(options))], true
}

func (s *Simulation) buildCarMission() (*Mission, bool) {
	px, py := s.playerPos()
	var candidates []int
	for i, car := range s.parked {
		d := math.Hypot(car.X-px, car.Y-py)
		if !car.Wreck && car.Fire == 0 && !car.Empty && !car.Cop && d >= 450 && d <= 2400 {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return nil, false
	}
	pick := candidates[s.missionRng.IntN(len(candidates))]
	drop, ok := s.dropoffPoint(vec{s.parked[pick].X, s.parked[pick].Y})
	if !ok {
		return nil, false
	}
	s.parked[pick].Mission = true
	return &Mission{
		Kind: MissionCar, Title: "CHOP SHOP", Reward: 400, Left: 480, dropoff: drop,
		Briefing: []string{"A CLIENT WANTS A SPECIFIC CAR.", "STEAL IT. BRING IT TO THE CHOP SHOP."},
	}, true
}

// missionCar finds the car a job is about, if it is standing somewhere.
func (s *Simulation) missionCar() (Vehicle, bool) {
	i := slices.IndexFunc(s.parked, func(v Vehicle) bool { return v.Mission })
	if i < 0 {
		return Vehicle{}, false
	}
	return s.parked[i], true
}

// stepMission runs the clock on the player's job and decides whether it is done, or has failed.
func (s *Simulation) stepMission() {
	m := s.mission
	// A story job has no clock and does not end when the player dies or is arrested: it waits.
	if m.Kind == MissionStory {
		s.stepStoryMission(m)
		return
	}
	m.Left -= stepSeconds
	switch {
	case s.wasted:
		s.endMission(false, "YOU DIED")
	case s.busted:
		s.endMission(false, "YOU WERE ARRESTED")
	case m.Left <= 0:
		s.endMission(false, "OUT OF TIME")
	default:
		switch m.Kind {
		case MissionWarehouse:
			s.stepWarehouseMission(m)
		case MissionTarget:
			s.stepTargetMission(m)
		case MissionCar:
			s.stepCarMission(m)
		case MissionEscort:
			s.stepEscortMission(m)
		}
	}
}

func (s *Simulation) stepWarehouseMission(m *Mission) {
	if m.Progress >= m.Goal {
		s.endMission(true, "")
		return
	}
	if m.Progress+s.CarriedValue() >= m.Goal {
		m.Objective = "SELL THE GOODS TO THE FENCE"
		return
	}
	m.Objective = fmt.Sprintf("ROB A WAREHOUSE: %d OF %d", m.Progress+s.CarriedValue(), m.Goal)
}

func (s *Simulation) stepTargetMission(m *Mission) {
	i := slices.IndexFunc(s.peds, func(p Pedestrian) bool { return p.Target })
	switch {
	case i < 0:
		s.endMission(false, "THE TARGET GOT AWAY")
	case s.peds[i].State == PedDown:
		s.endMission(true, "")
	default:
		m.Objective = "KNOCK DOWN THE MARKED MAN"
	}
}

func (s *Simulation) stepCarMission(m *Mission) {
	car, standing := s.missionCar()
	switch {
	case !s.onFoot && s.driveMission:
		px, py := s.car.X, s.car.Y
		switch {
		case s.carSink >= 1:
			s.endMission(false, "THE CAR SANK")
		case math.Hypot(px-float64(m.dropoff.X), py-float64(m.dropoff.Y)) <= dropRadius && s.car.Pace() <= dropMaxSpeed:
			s.endMission(true, "")
		default:
			m.Objective = "TAKE THE CAR TO THE CHOP SHOP"
		}
	case !standing || car.Wreck:
		s.endMission(false, "THE CAR IS GONE")
	default:
		m.Objective = "STEAL THE MARKED CAR"
	}
}

// endMission finishes the job, paying out if it was done, and starts the wait for the next call.
func (s *Simulation) endMission(passed bool, reason string) {
	m := s.mission
	event := MissionEvent{Kind: MissionFailed, Title: m.Title, Reason: reason}
	if passed {
		s.coins += m.Reward
		s.earned += m.Reward
		px, py := s.playerPos()
		s.payouts = append(s.payouts, Payout{Kind: PayoutMission, Amount: m.Reward, Multiplier: 1, X: px, Y: py})
		s.passed++
		event = MissionEvent{Kind: MissionPassed, Title: m.Title, Reward: m.Reward}
	}
	s.missionEvents = append(s.missionEvents, event)
	if passed && m.Kind == MissionEscort {
		// The witness gets out and walks off.
		px, py := s.playerPos()
		x, y := doorSpot(px, py, s.car.Angle, 1)
		s.peds = append(s.peds, Pedestrian{X: x, Y: y, State: PedWalking, Look: s.missionRng.IntN(PedLooks), speed: 16 + 10*s.missionRng.Float64(),
			from: s.nearestWalkableNode(x, y), to: s.nearestWalkableNode(x, y)})
	}
	s.removeMobCars()
	for i := range s.parked {
		s.parked[i].Mission = false
	}
	for i := range s.peds {
		s.peds[i].Target, s.peds[i].Escort = false, false
	}
	s.driveMission = false
	s.mission, s.nextRing = nil, s.ringGap()
}

// clearMissionMarks drops the flags a job sets on the world: the marked car and target, the escort, and any mob cars.
// It leaves s.mission alone, so a caller can start a fresh job in its place.
func (s *Simulation) clearMissionMarks() {
	s.removeMobCars()
	for i := range s.parked {
		s.parked[i].Mission = false
	}
	for i := range s.peds {
		s.peds[i].Target, s.peds[i].Escort = false, false
	}
	s.driveMission = false
}

// doorOutside is the point just outside the first door of the first interior of a kind.
func (c City) doorOutside(kind InteriorKind) (vec, bool) {
	for _, in := range c.Interiors {
		if in.Kind != kind {
			continue
		}
		for _, o := range in.Openings {
			if o.Kind == OpeningDoor {
				middle := o.Span.Min.Add(o.Span.Size().Div(2)).Sub(o.Inward.Mul(WallThickness + 6))
				return vec{float64(middle.X), float64(middle.Y)}, true
			}
		}
	}
	return vec{}, false
}

// nearestWarehouseDoor is the front door of the warehouse closest to a point.
func (c City) nearestWarehouseDoor(from vec) (vec, bool) {
	return c.nearestDoorOfKind(InteriorWarehouse, from)
}

// nearestBankDoor is the front door of the bank closest to a point.
func (c City) nearestBankDoor(from vec) (vec, bool) { return c.nearestDoorOfKind(InteriorBank, from) }

// nearestDoorOfKind is the front door of the building of a kind closest to a point.
func (c City) nearestDoorOfKind(kind InteriorKind, from vec) (vec, bool) {
	best, found, bestDistance := vec{}, false, math.Inf(1)
	for _, in := range c.Interiors {
		if in.Kind != kind {
			continue
		}
		for _, o := range in.Openings {
			if o.Kind != OpeningDoor {
				continue
			}
			middle := o.Span.Min.Add(o.Span.Size().Div(2)).Sub(o.Inward.Mul(WallThickness + 6))
			p := vec{float64(middle.X), float64(middle.Y)}
			if d := p.sub(from).length(); d < bestDistance {
				best, found, bestDistance = p, true, d
			}
			break
		}
	}
	return best, found
}

// Markers lists where the player should look, for the minimap and the screen: the goal of their job, and the person or
// car it is about, or else a booth that is ringing.
func (s *Simulation) Markers() []Marker {
	m := s.mission
	if m == nil {
		if s.ringBooth >= 0 {
			x, y := s.city.Booths[s.ringBooth].Centre()
			return []Marker{{X: x, Y: y, Kind: MarkerPhone}}
		}
		return nil
	}
	switch m.Kind {
	case MissionWarehouse:
		if m.Progress+s.CarriedValue() >= m.Goal {
			if p, ok := s.city.doorOutside(InteriorFence); ok {
				return []Marker{{X: p.x, Y: p.y, Kind: MarkerGoal}}
			}
			return nil
		}
		px, py := s.playerPos()
		if p, ok := s.city.nearestWarehouseDoor(vec{px, py}); ok {
			return []Marker{{X: p.x, Y: p.y, Kind: MarkerGoal}}
		}
	case MissionTarget:
		if i := slices.IndexFunc(s.peds, func(p Pedestrian) bool { return p.Target }); i >= 0 {
			return []Marker{{X: s.peds[i].X, Y: s.peds[i].Y, Kind: MarkerTarget}}
		}
	case MissionEscort:
		if m.aboard {
			return []Marker{{X: float64(m.dropoff.X), Y: float64(m.dropoff.Y), Kind: MarkerGoal}}
		}
		if ped, _, ok := s.waitingVIP(); ok {
			return []Marker{{X: ped.X, Y: ped.Y, Kind: MarkerTarget}}
		}
	case MissionCar:
		if !s.onFoot && s.driveMission {
			return []Marker{{X: float64(m.dropoff.X), Y: float64(m.dropoff.Y), Kind: MarkerGoal}}
		}
		if car, ok := s.missionCar(); ok {
			return []Marker{{X: car.X, Y: car.Y, Kind: MarkerTarget}}
		}
	case MissionStory:
		return s.storyMarkers()
	}
	return nil
}
