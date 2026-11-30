package game

import (
	"math"

	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

// shotCues are the bangs of this tick's shots: the player's weapon, or a pistol for anyone else's.
func shotCues(shots []drive.Shot, weapon drive.Weapon) []cue {
	var cues []cue
	for _, shot := range shots {
		c := cue{id: sfx.Pistol, x: shot.X, y: shot.Y}
		switch {
		case shot.Cop && shot.Weapon == drive.WeaponSMG:
			c.id, c.gain = sfx.SMG, 0.75
		case shot.Cop:
			c.gain, c.pitch = 0.75, 0.85
		case weapon == drive.WeaponSMG:
			c.id = sfx.SMG
		case weapon == drive.WeaponShotgun:
			c.id = sfx.Shotgun
		}
		cues = append(cues, c)
	}
	return cues
}

// hitCues are what rounds sound like when they strike.
func hitCues(hits []drive.BulletHit) []cue {
	var cues []cue
	for _, hit := range hits {
		c := cue{x: hit.X, y: hit.Y}
		switch hit.Surface {
		case drive.SurfaceCar:
			c.id = sfx.CarHit
		case drive.SurfacePerson:
			c.id = sfx.BodyHit
		default:
			c.id = sfx.Ricochet
		}
		cues = append(cues, c)
	}
	return cues
}

// impactCues are the player's car hitting things: a smash if it was fast, a bump if not.
func impactCues(impacts []drive.Impact) []cue {
	var cues []cue
	for _, hit := range impacts {
		speed := math.Abs(hit.Speed)
		c := cue{id: sfx.CrashLight, x: hit.X, y: hit.Y, gain: math.Max(0.4, math.Min(1, 0.4+speed/160))}
		if speed >= heavyCrash {
			c.id = sfx.CrashHeavy
		}
		cues = append(cues, c)
	}
	return cues
}

func explosionCues(explosions []drive.Explosion) []cue {
	var cues []cue
	for _, e := range explosions {
		cues = append(cues, cue{id: sfx.Explosion, x: e.X, y: e.Y})
	}
	return cues
}

// payoutCues chink for coins earned. A finished mission has its own fanfare, so it does not chink as well.
func payoutCues(payouts []drive.Payout) []cue {
	var cues []cue
	for _, p := range payouts {
		switch p.Kind {
		case drive.PayoutLoot, drive.PayoutBank:
			cues = append(cues, cue{id: sfx.CoinBig})
		case drive.PayoutMission:
		default:
			cues = append(cues, cue{id: sfx.Coin})
		}
	}
	return cues
}

// purchaseCues are the till for what was paid, and a chime for health that came with it or a car made good again.
func purchaseCues(purchases []drive.Purchase, heals []drive.Heal, repairs []drive.Repair) []cue {
	var cues []cue
	for _, p := range purchases {
		if p.Item == drive.PurchaseGoods && len(heals) > 0 {
			continue
		}
		cues = append(cues, cue{id: sfx.Register})
	}
	if len(heals) > 0 || len(repairs) > 0 {
		cues = append(cues, cue{id: sfx.Heal})
	}
	return cues
}

// missionCues are the pick-up of the phone, and the fanfare or the sad trombone at the end of a job.
func missionCues(events []drive.MissionEvent) []cue {
	var cues []cue
	for _, event := range events {
		switch event.Kind {
		case drive.MissionPassed:
			cues = append(cues, cue{id: sfx.JinglePass})
		case drive.MissionFailed:
			cues = append(cues, cue{id: sfx.JingleFail})
		default:
			cues = append(cues, cue{id: sfx.UISelect})
		}
	}
	return cues
}

// eventCues are the sounds of everything the simulation reported during the latest step.
func (g *Game) eventCues() []cue {
	sim := g.sim
	var cues []cue
	cues = append(cues, shotCues(sim.Shots(), sim.Weapon())...)
	cues = append(cues, hitCues(sim.BulletHits())...)
	cues = append(cues, impactCues(sim.Impacts())...)
	cues = append(cues, explosionCues(sim.Explosions())...)
	cues = append(cues, payoutCues(sim.Payouts())...)
	cues = append(cues, purchaseCues(sim.Purchases(), sim.Heals(), sim.Repairs())...)
	cues = append(cues, missionCues(sim.MissionEvents())...)
	for _, splash := range sim.Splashes() {
		cues = append(cues, cue{id: sfx.Splash, x: splash.X, y: splash.Y, gain: 0.4, pitch: 1.4})
	}
	return cues
}

// footstepSound is what a step sounds like on the ground the player is on.
func footstepSound(inside bool, style drive.FloorStyle, sand bool) sfx.ID {
	switch {
	case inside && style == drive.FloorBoards:
		return sfx.FootWood
	case inside && style == drive.FloorCarpet:
		return sfx.FootCarpet
	case !inside && sand:
		return sfx.FootSand
	}
	return sfx.FootPavement
}

// soundSnapshot is what the sound system looks at each tick to notice what the player has done: things the simulation
// does not report as events but leaves for the game to see changing.
type soundSnapshot struct {
	x, y     float64
	onFoot   bool
	inside   bool
	kind     drive.InteriorKind
	style    drive.FloorStyle
	onSand   bool
	weapon   drive.Weapon
	carrying int
	struck   int
	inSea    bool
	stride   float64
	speed    float64
	braking  bool
}

// soundWatch remembers the last tick's snapshot, to hear what changed.
type soundWatch struct {
	last      soundSnapshot
	seen      bool
	footsteps int // Whole footsteps walked so far.
}

// soundSnapshot looks at the player now.
func (g *Game) soundSnapshot(ear listener) soundSnapshot {
	sim := g.sim
	now := soundSnapshot{
		x: ear.x, y: ear.y, onFoot: sim.OnFoot(), weapon: sim.Weapon(), carrying: len(sim.Carrying()), struck: sim.Struck(),
		inSea: sim.PlayerInSea(), speed: sim.Speed(), braking: sim.Car().IsBraking,
	}
	if now.onFoot {
		now.stride = sim.Walker().Stride
		now.onSand = sim.City().OnSand(ear.x, ear.y)
	}
	if ear.interior >= 0 {
		in := sim.City().Interiors[ear.interior]
		now.inside, now.kind, now.style = true, in.Kind, in.Style
	}
	return now
}

// shopKind is a building with a bell on its door.
func shopKind(kind drive.InteriorKind) bool {
	return kind == drive.InteriorGunShop || kind == drive.InteriorStore || kind == drive.InteriorCafe
}

// cues are the sounds of what changed since the last snapshot: doors, footsteps, weapons, loot, blows and splashes.
func (w *soundWatch) cues(now soundSnapshot) []cue {
	before, seen := w.last, w.seen
	w.last, w.seen = now, true
	if !seen {
		w.footsteps = int(now.stride / footstepLength)
		return nil
	}
	at := func(id sfx.ID) cue { return cue{id: id, x: now.x, y: now.y} }
	var cues []cue
	switch {
	case before.onFoot && !now.onFoot:
		cues = append(cues, at(sfx.DoorClose), cue{id: sfx.EngineStart})
	case !before.onFoot && now.onFoot:
		cues = append(cues, at(sfx.DoorOpen))
	}
	switch {
	case !before.inside && now.inside && shopKind(now.kind):
		cues = append(cues, at(sfx.DoorOpen), at(sfx.ShopBell))
	case !before.inside && now.inside:
		cues = append(cues, at(sfx.DoorOpen))
	case before.inside && !now.inside:
		cues = append(cues, at(sfx.DoorClose))
	}
	if now.onFoot && before.onFoot && now.weapon != before.weapon {
		cues = append(cues, cue{id: sfx.WeaponSwitch})
	}
	if now.carrying > before.carrying {
		cues = append(cues, cue{id: sfx.Loot})
	}
	if now.struck > before.struck {
		cues = append(cues, at(sfx.Thump))
	}
	if now.inSea && !before.inSea {
		cues = append(cues, cue{id: sfx.Splash, x: now.x, y: now.y})
	}
	if now.onFoot {
		steps := int(now.stride / footstepLength)
		if steps < w.footsteps {
			w.footsteps = steps
		}
		if steps > w.footsteps {
			cues = append(cues, at(footstepSound(now.inside, now.style, now.onSand)))
		}
		w.footsteps = steps
	}
	if !now.onFoot && now.braking && math.Abs(now.speed) > hardBraking {
		c := at(sfx.Screech)
		c.gain = math.Min(1, math.Abs(now.speed)/drive.MaxSpeed)
		cues = append(cues, c)
	}
	return cues
}
