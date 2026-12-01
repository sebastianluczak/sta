package drive

import (
	"image"
	"math"
)

const (
	dayGuards   = 4 // On the warehouse floor in daylight.
	nightGuards = 2 // Still there after dark.
	// A bank has a single guard, on shift day and night, armed with an SMG.
	bankGuards = 1
	// patrolPoints is how many places a guard's rounds visit.
	patrolPoints = 8
	// guardClearOfDoor keeps a guard from starting right where the player walks in.
	guardClearOfDoor = 50

	guardHealth      = 60.0
	guardSight       = 120.0 // How far a guard sees an intruder by day, with a clear view.
	guardNightSight  = 80.0  // And after dark, when the lamps leave the aisles dim.
	guardCone        = 55 * math.Pi / 180
	guardNotice      = 22.0 // Anyone this close is noticed fast, whichever way the guard faces.
	guardSuspicion   = 0.8  // Seconds of watching the player before a guard raises the alarm.
	guardSuspectAt   = 0.3  // After this long the guard says something and turns to look.
	guardNoticeRate  = 4.0  // How much faster suspicion builds on someone right beside the guard.
	guardCalmRate    = 0.5  // How fast suspicion drains once the player is out of sight.
	guardRange       = 130.0
	guardPatrolSpeed = 16.0
	guardSpeed       = 30.0
	guardFireEvery   = 0.75
	guardDraw        = 0.35 // Pause between seeing the player and the first shot.
	guardDamage      = 9.0
	guardSpread      = 0.07
	guardBulletSpeed = 380.0
	guardBulletReach = 240.0
	guardLoseSeconds = 6.0 // Out of sight this long and a hunting guard gives up and goes back to their rounds.
	guardRadio       = 0.8 // How long the others take to join the hunt once one has seen the player.
)

// warehouseRestock is how long a player must stay away for a warehouse or bank to be restocked and its guards replaced.
const warehouseRestock = 300.0

// stepGuard runs one guard for a tick: patrolling until they see the player or hear a shot, then hunting and shooting.
func (s *Simulation) stepGuard(in Interior, crowd []Occupant, o *Occupant, state *alarm, heard bool) {
	if o.Mood == MoodDown {
		return
	}
	sees := s.guardSees(in, o)
	if o.Mood != MoodAlert && s.suspect(o, sees) < guardSuspicion && !heard {
		if o.suspicion < guardSuspectAt {
			s.patrol(in, o)
		}
		return
	}
	if o.Mood != MoodAlert {
		s.raiseGuards(crowd, o, state, sees)
	}

	o.fireWait -= stepSeconds
	player := image.Pt(int(s.walker.X), int(s.walker.Y))
	if sees {
		o.lost, o.lastSeen = 0, player
	} else if o.lost += stepSeconds; o.lost > guardLoseSeconds {
		o.Mood, o.path, o.pause = MoodCalm, nil, 2
		return
	}
	distance := math.Hypot(s.walker.X-o.X, s.walker.Y-o.Y)
	if sees && distance <= guardRange {
		o.Heading = math.Atan2(s.walker.Y-o.Y, s.walker.X-o.X)
		o.path = nil
		if o.fireWait <= 0 {
			s.guardFires(o)
		}
		return
	}
	// Close in on where the player is, or was last seen.
	if o.repath -= stepSeconds; o.repath <= 0 || len(o.path) == 0 {
		o.repath = 0.5
		from := image.Pt(int(o.X), int(o.Y))
		if start, ok := in.grid.nearestFree(from); ok {
			if path := in.grid.path(start, o.lastSeen, nil); path != nil {
				o.path = path
			}
		}
	}
	if len(o.path) > 0 {
		walkPath(o, guardSpeed)
	}
}

// suspect builds up or drains a guard's suspicion of the player and returns it. A guard who is starting to suspect
// something stops, says so and turns to look, which gives the player a moment to get out of sight.
func (s *Simulation) suspect(o *Occupant, sees bool) float64 {
	if !sees {
		o.suspicion = math.Max(0, o.suspicion-guardCalmRate*stepSeconds)
		if o.suspicion == 0 {
			o.suspect = false
		}
		return o.suspicion
	}
	rate := 1.0
	if math.Hypot(s.walker.X-o.X, s.walker.Y-o.Y) <= guardNotice {
		rate = guardNoticeRate
	}
	o.suspicion += rate * stepSeconds
	if o.suspicion >= guardSuspectAt {
		o.Heading = math.Atan2(s.walker.Y-o.Y, s.walker.X-o.X)
		if !o.suspect {
			o.suspect = true
			s.say(o.X, o.Y, "HM?", false)
		}
	}
	return o.suspicion
}

// sightReach is how far a guard sees: less once it is dark.
func (s *Simulation) sightReach() float64 {
	if s.daytime {
		return guardSight
	}
	return guardNightSight
}

// guardSees reports whether a guard can see the player: close by, or within their field of view with nothing tall in
// the way.
func (s *Simulation) guardSees(in Interior, o *Occupant) bool {
	if !s.onFoot || s.wasted || s.busted {
		return false
	}
	dx, dy := s.walker.X-o.X, s.walker.Y-o.Y
	distance := math.Hypot(dx, dy)
	if distance > s.sightReach() || !in.sees(o.X, o.Y, s.walker.X, s.walker.Y) {
		return false
	}
	if distance <= guardNotice {
		return true
	}
	return math.Abs(math.Remainder(math.Atan2(dy, dx)-o.Heading, 2*math.Pi)) <= guardCone
}

// raiseGuards turns a guard on the player and radios the rest. The first alarm in a building is shouted aloud, and is
// a crime the police hear about.
func (s *Simulation) raiseGuards(crowd []Occupant, first *Occupant, state *alarm, seen bool) {
	player := image.Pt(int(s.walker.X), int(s.walker.Y))
	turn := func(o *Occupant, wait float64) {
		o.Mood, o.lost, o.lastSeen, o.repath, o.path, o.suspicion = MoodAlert, 0, player, 0, nil, 0
		o.fireWait = wait
	}
	turn(first, guardDraw)
	for i := range crowd {
		if o := &crowd[i]; o.Role == RoleGuard && o.Mood == MoodCalm {
			turn(o, guardRadio)
		}
	}
	if !state.raised {
		state.raised = true
		s.commit(CrimeTrespass)
		line := "WHO IS SHOOTING?!"
		if seen {
			line = "HEY! STOP RIGHT THERE!"
		}
		s.say(first.X, first.Y, line, true)
	}
}

// patrol walks a guard between the points of the warehouse's rounds, pausing at each.
func (s *Simulation) patrol(in Interior, o *Occupant) {
	if o.pause > 0 {
		o.pause -= stepSeconds
		return
	}
	if len(o.path) == 0 {
		if len(in.Patrol) < 2 {
			o.pause = 3
			return
		}
		to := in.Patrol[s.npcRng.IntN(len(in.Patrol))]
		start, ok := in.grid.nearestFree(image.Pt(int(o.X), int(o.Y)))
		if !ok {
			o.pause = 2
			return
		}
		if path := in.grid.path(start, to, nil); path != nil {
			o.path = path
		} else {
			o.pause = 1
		}
		return
	}
	if walkPath(o, guardPatrolSpeed) {
		o.pause = 1 + 2*s.npcRng.Float64()
	}
}

// guardFires shoots at the player: a police round, which the furniture stops and a warehouse's racks make useful cover
// against.
func (s *Simulation) guardFires(o *Occupant) {
	sin, cos := math.Sincos(o.Heading)
	x, y := o.X+cos*muzzleReach, o.Y+sin*muzzleReach
	spread, speed, damage, reach, interval := guardSpread, guardBulletSpeed, guardDamage, guardBulletReach, guardFireEvery
	if o.Weapon == WeaponSMG {
		spec := weaponSpecs[WeaponSMG]
		spread, speed, damage, reach, interval = spec.spread, spec.speed, spec.damage, spec.reach, spec.interval
	}
	angle := math.Atan2(s.walker.Y-y, s.walker.X-x) + (s.combatRng.Float64()*2-1)*spread
	s.spawnBullet(x, y, angle, speed, damage, reach, true)
	s.shots = append(s.shots, Shot{X: x, Y: y, Angle: angle, Cop: true, Weapon: o.Weapon})
	o.fireWait = interval
}

// guardRoundHits applies one of the player's rounds to a guard it has reached, if any.
func (s *Simulation) guardRoundHits(b *Bullet) bool {
	index, ok := s.city.InteriorAt(b.X, b.Y)
	if !ok {
		return false
	}
	crowd := s.crowds[index]
	for i := range crowd {
		o := &crowd[i]
		if o.Role != RoleGuard || o.Mood == MoodDown || math.Hypot(o.X-b.X, o.Y-b.Y) > bulletRadius {
			continue
		}
		s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfacePerson})
		s.hurtGuard(crowd, o, b.damage, math.Atan2(b.VY, b.VX))
		return true
	}
	return false
}

// hurtGuard damages a guard; one who runs out of health goes down for good, and the rest of the guards are on to the
// player.
func (s *Simulation) hurtGuard(crowd []Occupant, o *Occupant, amount, angle float64) {
	o.health -= amount
	if o.health > 0 {
		if o.Mood != MoodAlert {
			index, _ := s.Inside()
			s.raiseGuards(crowd, o, s.alarms[index], false)
		}
		return
	}
	o.Mood, o.path = MoodDown, nil
	s.spillDrink(o.X, o.Y, angle)
	s.commit(CrimeGuardDown)
}
