package drive

import (
	"image"
	"math"
)

const (
	bulletStep   = 3.0 // The most a round moves between checks, so it cannot skip over a pedestrian.
	bulletRadius = 4.0 // How close to a pedestrian, officer or the player a round must get to hit.
	// A round that hits a car does this share of its damage to it: cars are tougher than people.
	carDamageShare = 0.6
	// TODO: they stay down until emergency services arrive on scene and stay there for some duration.
	pedDownShot = 3.5 // Seconds a bystander stays on the ground after being hit.
)

// Bullet is a round in flight.
type Bullet struct {
	X, Y, VX, VY float64
	Cop          bool // Fired by the police.

	damage, left float64
}

// Surface is what a round hit, for the game to throw the right sparks.
type Surface int

const (
	SurfaceWall Surface = iota + 1
	SurfaceCar
	SurfacePerson
)

// BulletHit is a round striking something.
type BulletHit struct {
	X, Y    float64
	Surface Surface
}

// Bullets returns the rounds in flight. The slice is only valid until the next Step and is read-only.
func (s *Simulation) Bullets() []Bullet { return s.bullets }

// BulletHits returns what rounds struck during the latest Step. The slice is only valid until the next Step.
func (s *Simulation) BulletHits() []BulletHit { return s.bulletHits }

func (s *Simulation) spawnBullet(x, y, angle, speed, damage, reach float64, cop bool) {
	sin, cos := math.Sincos(angle)
	s.bullets = append(s.bullets, Bullet{X: x, Y: y, VX: cos * speed, VY: sin * speed, Cop: cop, damage: damage, left: reach})
}

// blocksBullet reports whether a point is somewhere a round cannot go: off the map or inside a building.
func (c City) blocksBullet(x, y float64) bool {
	if !image.Pt(int(math.Floor(x)), int(math.Floor(y))).In(c.Playable) {
		return true
	}
	col, row := int(x)/blockPitch, int(y)/blockPitch
	if col >= columns || row >= rows {
		return false
	}
	pt := image.Pt(int(math.Floor(x)), int(math.Floor(y)))
	block := c.Blocks[row*columns+col]
	for i, building := range block.Buildings {
		if index := block.interiorIndex(i); index >= 0 {
			if c.Interiors[index].blocksPoint(pt) {
				return true
			}
			continue
		}
		if pt.In(building) {
			return true
		}
	}
	return false
}

// stepBullets flies every round forward, stopping each at the first thing it hits.
func (s *Simulation) stepBullets() {
	live := s.bullets[:0]
	for _, b := range s.bullets {
		travel := math.Hypot(b.VX, b.VY) * stepSeconds
		steps := max(1, int(math.Ceil(travel/bulletStep)))
		dx, dy := b.VX*stepSeconds/float64(steps), b.VY*stepSeconds/float64(steps)
		hit := false
		for range steps {
			b.X += dx
			b.Y += dy
			if hit = s.bulletStrikes(&b); hit {
				break
			}
		}
		if b.left -= travel; !hit && b.left > 0 {
			live = append(live, b)
		}
	}
	s.bullets = live
}

// bulletStrikes tests a round against everything it could hit and applies the damage. It reports whether it hit.
func (s *Simulation) bulletStrikes(b *Bullet) bool {
	if s.city.blocksBullet(b.X, b.Y) {
		s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfaceWall})
		return true
	}

	for i := range s.traffic {
		if car := &s.traffic[i].Vehicle; s.bulletHitsCar(b, car) {
			return true
		}
	}
	for i := range s.parked {
		if s.bulletHitsCar(b, &s.parked[i]) {
			return true
		}
	}

	if b.Cop {
		return s.copRoundHitsPlayer(b)
	}
	for i := range s.peds {
		ped := &s.peds[i]
		if ped.State == PedDown || ped.Escort || math.Hypot(ped.X-b.X, ped.Y-b.Y) > bulletRadius {
			continue
		}
		ped.State, ped.timer = PedDown, pedDownShot
		s.spillDrink(ped.X, ped.Y, math.Atan2(b.VY, b.VX))
		s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfacePerson})
		s.commit(CrimeShootPed)
		return true
	}
	for i := range s.cops {
		cop := &s.cops[i]
		if cop.Down || math.Hypot(cop.X-b.X, cop.Y-b.Y) > bulletRadius {
			continue
		}
		s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfacePerson})
		s.hurtCop(cop, b.damage, math.Atan2(b.VY, b.VX))
		return true
	}
	return s.guardRoundHits(b)
}

// bulletHitsCar damages a car a round has struck. Police rounds pass over police cars.
func (s *Simulation) bulletHitsCar(b *Bullet, car *Vehicle) bool {
	if math.Abs(car.X-b.X) > vehicleLength || math.Abs(car.Y-b.Y) > vehicleLength || distanceToCar(b.X, b.Y, *car) > 0 {
		return false
	}
	if b.Cop && (car.Cop || car.Mob) {
		return false
	}
	s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfaceCar})
	if !car.Wreck {
		damage(car, b.damage*carDamageShare)
	}
	if !b.Cop && car.Cop {
		s.commit(CrimeShootCop)
	}
	return true
}

// copRoundHitsPlayer applies a police round to the player on foot, or to their car.
func (s *Simulation) copRoundHitsPlayer(b *Bullet) bool {
	if s.onFoot {
		if math.Hypot(s.walker.X-b.X, s.walker.Y-b.Y) > bulletRadius {
			return false
		}
		s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfacePerson})
		if s.god {
			return true // IDDQD: gunfire cannot hurt the player.
		}
		if s.hp = math.Max(0, s.hp-b.damage); s.hp == 0 && !s.wasted {
			s.wasted = true
		}
		return true
	}
	if distanceToCar(b.X, b.Y, Vehicle{X: s.car.X, Y: s.car.Y, Angle: s.car.Angle}) > 0 {
		return false
	}
	s.bulletHits = append(s.bulletHits, BulletHit{X: b.X, Y: b.Y, Surface: SurfaceCar})
	s.damagePlayerCar(b.damage * carDamageShare)
	s.hurtVIP(b.damage * vipBulletShare)
	return true
}
