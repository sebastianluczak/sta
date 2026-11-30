package game

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

func TestSpatializeFallsWithDistanceAndPansToTheSide(t *testing.T) {
	t.Parallel()

	if gain, pan := spatialize(100, 100, 100, 100, 500); gain != 1 || pan != 0 {
		t.Errorf("a sound at the listener = %v, %v; want full volume dead centre", gain, pan)
	}
	if gain, _ := spatialize(0, 0, 500, 0, 500); gain != 0 {
		t.Errorf("a sound at the edge of its reach has volume %v", gain)
	}
	if gain, _ := spatialize(0, 0, 900, 0, 500); gain != 0 {
		t.Errorf("a sound beyond its reach has volume %v", gain)
	}
	previous := 2.0
	for d := 0.0; d < 500; d += 25 {
		gain, _ := spatialize(0, 0, d, 0, 500)
		if gain > previous {
			t.Fatalf("volume rises with distance at %v", d)
		}
		previous = gain
	}
	if _, left := spatialize(0, 0, -100, 0, 500); left >= 0 {
		t.Errorf("a sound on the left pans %v", left)
	}
	if _, right := spatialize(0, 0, 100, 0, 500); right <= 0 {
		t.Errorf("a sound on the right pans %v", right)
	}
	if _, far := spatialize(0, 0, 400, 0, 500); math.Abs(far) > maxPan {
		t.Errorf("a sound far to one side pans %v, past the limit %v", far, maxPan)
	}
	if _, above := spatialize(0, 0, 0, -200, 500); above != 0 {
		t.Errorf("a sound straight ahead pans %v", above)
	}
}

func TestEverySoundHasASensibleSpec(t *testing.T) {
	t.Parallel()

	for id := sfx.ID(0); id < sfx.Count; id++ {
		spec := soundSpecs[id]
		if spec.gain <= 0 || spec.gain > 1 {
			t.Errorf("%v has gain %v", id, spec.gain)
		}
		if spec.priority <= 0 {
			t.Errorf("%v has no priority", id)
		}
		if spec.reach < 0 || spec.cooldown < 0 {
			t.Errorf("%v has a negative reach or cooldown", id)
		}
	}
	for _, id := range []sfx.ID{sfx.Pistol, sfx.Explosion, sfx.CrashHeavy, sfx.FootWood, sfx.DoorOpen, sfx.SirenLoop, sfx.PhoneRing} {
		if soundSpecs[id].reach == 0 {
			t.Errorf("%v happens somewhere, so it should have a reach", id)
		}
	}
	for _, id := range []sfx.ID{sfx.UIMove, sfx.Coin, sfx.Wasted, sfx.Deny} {
		if soundSpecs[id].reach != 0 {
			t.Errorf("%v is not somewhere in the world, so it should be heard everywhere", id)
		}
	}
	if soundSpecs[sfx.Explosion].reach <= soundSpecs[sfx.Pistol].reach {
		t.Error("an explosion should carry further than a pistol")
	}
}

func TestANilSoundSystemIsSilentAndSafe(t *testing.T) {
	t.Parallel()

	var s *soundSystem
	s.tick()
	s.play(cue{id: sfx.Pistol}, listener{})
	s.beep(sfx.UIMove)
	s.toggleMute()
	s.pause()
	s.reset()
	s.getIn()
	g := newMenuTestGame()
	g.updateSound()
	g.sound.beep(sfx.Deny)
}

func TestPistolShotsAreCopsAndOthersByTheWeaponInHand(t *testing.T) {
	t.Parallel()

	shots := []drive.Shot{{X: 1, Y: 2}, {X: 3, Y: 4, Cop: true}}
	for weapon, want := range map[drive.Weapon]sfx.ID{drive.WeaponPistol: sfx.Pistol, drive.WeaponSMG: sfx.SMG, drive.WeaponShotgun: sfx.Shotgun} {
		cues := shotCues(shots, weapon)
		if len(cues) != 2 || cues[0].id != want {
			t.Errorf("player's shot with %v = %+v, want %v", weapon, cues, want)
		}
		if cues[1].id != sfx.Pistol || cues[1].x != 3 || cues[1].y != 4 {
			t.Errorf("a cop's shot should be a pistol at the cop: %+v", cues[1])
		}
		if cues[1].pitch >= 1 || cues[1].gain >= 1 {
			t.Errorf("a cop's shot should be lower and quieter than the player's: %+v", cues[1])
		}
	}
}

func TestBulletHitsSoundLikeWhatTheyHit(t *testing.T) {
	t.Parallel()

	cues := hitCues([]drive.BulletHit{{Surface: drive.SurfaceWall}, {Surface: drive.SurfaceCar}, {Surface: drive.SurfacePerson}})
	want := []sfx.ID{sfx.Ricochet, sfx.CarHit, sfx.BodyHit}
	for i, c := range cues {
		if c.id != want[i] {
			t.Errorf("hit %d = %v, want %v", i, c.id, want[i])
		}
	}
}

func TestBankGuardSMGSound(t *testing.T) {
	t.Parallel()

	cues := shotCues([]drive.Shot{{Cop: true, Weapon: drive.WeaponSMG}}, drive.WeaponPistol)
	if len(cues) != 1 || cues[0].id != sfx.SMG {
		t.Fatalf("bank guard shot sounds: %+v", cues)
	}
}

func TestCrashesAreHeavyWhenFastAndLouderTheFasterTheyAre(t *testing.T) {
	t.Parallel()

	cues := impactCues([]drive.Impact{{Speed: 20}, {Speed: 60}, {Speed: -120}})
	if cues[0].id != sfx.CrashLight || cues[1].id != sfx.CrashLight || cues[2].id != sfx.CrashHeavy {
		t.Errorf("crashes = %v %v %v", cues[0].id, cues[1].id, cues[2].id)
	}
	if !(cues[0].gain < cues[1].gain && cues[1].gain < cues[2].gain) {
		t.Errorf("faster crashes should be louder: %v %v %v", cues[0].gain, cues[1].gain, cues[2].gain)
	}
	for _, c := range cues {
		if c.gain <= 0 || c.gain > 1 {
			t.Errorf("crash gain %v out of range", c.gain)
		}
	}
}

func TestPayoutsChinkExceptMissionsWhichHaveAFanfare(t *testing.T) {
	t.Parallel()

	cues := payoutCues([]drive.Payout{{Kind: drive.PayoutCrash}, {Kind: drive.PayoutLoot}, {Kind: drive.PayoutMission}, {Kind: drive.PayoutCarjack}})
	var ids []sfx.ID
	for _, c := range cues {
		ids = append(ids, c.id)
	}
	want := []sfx.ID{sfx.Coin, sfx.CoinBig, sfx.Coin}
	if len(ids) != len(want) {
		t.Fatalf("payout sounds = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("payout sounds = %v, want %v", ids, want)
		}
	}
}

func TestPurchasesRingTheTillAndHealingChimes(t *testing.T) {
	t.Parallel()

	ids := func(cues []cue) (out []sfx.ID) {
		for _, c := range cues {
			out = append(out, c.id)
		}
		return out
	}
	if got := ids(purchaseCues([]drive.Purchase{{Item: drive.PurchaseWeapon}}, nil, nil)); len(got) != 1 || got[0] != sfx.Register {
		t.Errorf("buying a gun = %v, want the till", got)
	}
	if got := ids(purchaseCues([]drive.Purchase{{Item: drive.PurchaseGoods}}, []drive.Heal{{Amount: 10}}, nil)); len(got) != 1 || got[0] != sfx.Heal {
		t.Errorf("buying food that heals = %v, want just the chime", got)
	}
	if got := ids(purchaseCues([]drive.Purchase{{Item: drive.PurchaseRepair}}, nil, []drive.Repair{{}})); len(got) != 2 {
		t.Errorf("a repair = %v, want the till and a chime", got)
	}
	if got := purchaseCues(nil, nil, nil); len(got) != 0 {
		t.Errorf("nothing bought made a sound: %v", got)
	}
}

func TestMissionEventsSoundTheStartAndTheEnd(t *testing.T) {
	t.Parallel()

	cues := missionCues([]drive.MissionEvent{{Kind: drive.MissionStarted}, {Kind: drive.MissionPassed}, {Kind: drive.MissionFailed}})
	want := []sfx.ID{sfx.UISelect, sfx.JinglePass, sfx.JingleFail}
	for i, c := range cues {
		if c.id != want[i] {
			t.Errorf("mission event %d = %v, want %v", i, c.id, want[i])
		}
	}
}

func TestFootstepsSoundLikeTheFloor(t *testing.T) {
	t.Parallel()

	cases := []struct {
		inside bool
		style  drive.FloorStyle
		sand   bool
		want   sfx.ID
	}{
		{false, 0, false, sfx.FootPavement},
		{false, 0, true, sfx.FootSand},
		{true, drive.FloorBoards, false, sfx.FootWood},
		{true, drive.FloorCarpet, false, sfx.FootCarpet},
		{true, drive.FloorTiles, false, sfx.FootPavement},
		{true, drive.FloorConcrete, true, sfx.FootPavement},
	}
	for _, tt := range cases {
		if got := footstepSound(tt.inside, tt.style, tt.sand); got != tt.want {
			t.Errorf("footstepSound(%v, %v, %v) = %v, want %v", tt.inside, tt.style, tt.sand, got, tt.want)
		}
	}
}

func ids(cues []cue) []sfx.ID {
	var out []sfx.ID
	for _, c := range cues {
		out = append(out, c.id)
	}
	return out
}

func has(cues []cue, id sfx.ID) bool {
	for _, c := range cues {
		if c.id == id {
			return true
		}
	}
	return false
}

func TestWatchSaysNothingOnItsFirstLook(t *testing.T) {
	t.Parallel()

	var w soundWatch
	if cues := w.cues(soundSnapshot{onFoot: true, inside: true, kind: drive.InteriorStore, carrying: 3, stride: 1234}); len(cues) != 0 {
		t.Errorf("the first look made sounds: %v", ids(cues))
	}
}

func TestWatchHearsFootstepsEveryStrideLength(t *testing.T) {
	t.Parallel()

	var w soundWatch
	now := soundSnapshot{onFoot: true, style: drive.FloorBoards}
	w.cues(now)
	steps := 0
	for stride := 0.0; stride < footstepLength*10; stride += 1 {
		now.stride = stride
		for _, c := range w.cues(now) {
			if c.id != sfx.FootPavement {
				t.Fatalf("outdoors step = %v", c.id)
			}
			steps++
		}
	}
	if steps != 9 && steps != 10 {
		t.Errorf("ten stride lengths gave %d footsteps", steps)
	}
	now.stride = 0
	if cues := w.cues(now); len(cues) != 0 {
		t.Error("a stride that starts over (a new game) should not make a step")
	}
	now.inside = true
	w.cues(now)
	now.stride = footstepLength
	if got := w.cues(now); len(got) != 1 || got[0].id != sfx.FootWood {
		t.Errorf("an indoor step on boards = %v, want a wooden one", ids(got))
	}
	now.stride = footstepLength + 1
	if got := w.cues(now); len(got) != 0 {
		t.Errorf("a short shuffle made a step: %v", ids(got))
	}
}

func TestWatchHearsDoorsAndEngineStarts(t *testing.T) {
	t.Parallel()

	var w soundWatch
	w.cues(soundSnapshot{onFoot: true})
	got := w.cues(soundSnapshot{onFoot: false})
	if !has(got, sfx.DoorClose) || !has(got, sfx.EngineStart) {
		t.Errorf("getting into a car = %v, want the door and the starter", ids(got))
	}
	got = w.cues(soundSnapshot{onFoot: true})
	if !has(got, sfx.DoorOpen) || has(got, sfx.EngineStart) {
		t.Errorf("getting out = %v, want just the door", ids(got))
	}
}

func TestWatchRingsTheBellOnShopDoorsOnly(t *testing.T) {
	t.Parallel()

	for kind, bell := range map[drive.InteriorKind]bool{
		drive.InteriorGunShop: true, drive.InteriorStore: true, drive.InteriorCafe: true,
		drive.InteriorOffice: false, drive.InteriorWarehouse: false, drive.InteriorFence: false,
	} {
		var w soundWatch
		w.cues(soundSnapshot{onFoot: true})
		got := w.cues(soundSnapshot{onFoot: true, inside: true, kind: kind})
		if !has(got, sfx.DoorOpen) || has(got, sfx.ShopBell) != bell {
			t.Errorf("walking into kind %v = %v, want a door and a bell=%v", kind, ids(got), bell)
		}
		if out := w.cues(soundSnapshot{onFoot: true}); !has(out, sfx.DoorClose) {
			t.Errorf("walking out of kind %v = %v, want the door", kind, ids(out))
		}
	}
}

func TestWatchHearsWeaponsLootBlowsAndSplashes(t *testing.T) {
	t.Parallel()

	var w soundWatch
	w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponPistol})
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG}); !has(got, sfx.WeaponSwitch) {
		t.Errorf("switching weapon = %v", ids(got))
	}
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG, carrying: 1}); !has(got, sfx.Loot) {
		t.Errorf("picking up loot = %v", ids(got))
	}
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG, carrying: 0}); has(got, sfx.Loot) {
		t.Errorf("selling the loot rustled: %v", ids(got))
	}
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG, struck: 1}); !has(got, sfx.Thump) {
		t.Errorf("hitting someone = %v", ids(got))
	}
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG, struck: 1, inSea: true}); !has(got, sfx.Splash) {
		t.Errorf("falling in the sea = %v", ids(got))
	}
	if got := w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponSMG, struck: 1, inSea: true}); has(got, sfx.Splash) {
		t.Errorf("staying in the sea splashed again: %v", ids(got))
	}
}

func TestWatchDoesNotClickWeaponsWhenGettingInACar(t *testing.T) {
	t.Parallel()

	var w soundWatch
	w.cues(soundSnapshot{onFoot: true, weapon: drive.WeaponPistol})
	if got := w.cues(soundSnapshot{onFoot: false, weapon: drive.WeaponNone}); has(got, sfx.WeaponSwitch) {
		t.Errorf("a weapon change off foot made a click: %v", ids(got))
	}
}

func TestWatchScreechesOnlyForHardBraking(t *testing.T) {
	t.Parallel()

	var w soundWatch
	w.cues(soundSnapshot{})
	for _, tt := range []struct {
		speed   float64
		braking bool
		want    bool
	}{{120, true, true}, {-120, true, true}, {120, false, false}, {40, true, false}} {
		got := w.cues(soundSnapshot{speed: tt.speed, braking: tt.braking})
		if has(got, sfx.Screech) != tt.want {
			t.Errorf("speed %v braking %v: screech = %v, want %v", tt.speed, tt.braking, has(got, sfx.Screech), tt.want)
		}
	}
	got := w.cues(soundSnapshot{speed: 130, braking: true})
	if len(got) != 1 || got[0].gain <= 0.9 {
		t.Errorf("braking from top speed = %+v, want a loud screech", got)
	}
}

func TestEngineSoundRisesWithSpeedAndIsSilentWhenBroken(t *testing.T) {
	t.Parallel()

	idleGain, idlePitch := engineSound(0, drive.MaxHealth, 0, 10)
	fastGain, fastPitch := engineSound(drive.MaxSpeed, drive.MaxHealth, 0, 10)
	if !(fastGain > idleGain && fastPitch > idlePitch) {
		t.Errorf("a fast engine (%v, %v) should be louder and higher than an idling one (%v, %v)", fastGain, fastPitch, idleGain, idlePitch)
	}
	if idleGain <= 0 || fastGain > 1 {
		t.Errorf("engine volume %v to %v out of range", idleGain, fastGain)
	}
	prevPitch := 0.0
	for speed := 0.0; speed <= drive.MaxSpeed*2; speed += 5 {
		_, pitch := engineSound(speed, drive.MaxHealth, 0, 10)
		if pitch < prevPitch {
			t.Fatalf("pitch falls with speed at %v", speed)
		}
		prevPitch = pitch
	}
	if _, over := engineSound(drive.MaxSpeed*3, drive.MaxHealth, 0, 10); over != fastPitch {
		t.Errorf("pitch should stop rising at top speed: %v vs %v", over, fastPitch)
	}
	if reverse, _ := engineSound(-drive.MaxSpeed/2, drive.MaxHealth, 0, 10); reverse <= idleGain {
		t.Error("reversing fast should be louder than idling")
	}
	if g, _ := engineSound(50, 0, 0, 10); g != 0 {
		t.Error("a broken-down car still has an engine running")
	}
	if g, _ := engineSound(50, drive.MaxHealth, 0, 0); g != 0 {
		t.Error("the engine is heard before the starter has finished")
	}
	if g, _ := engineSound(50, drive.MaxHealth, 0, 10); g <= 0 {
		t.Error("the engine should be heard once started")
	}
	if g, _ := engineSound(50, drive.MaxHealth, 1, 10); g != 0 {
		t.Error("an engine under water is still heard")
	}
	early, _ := engineSound(50, drive.MaxHealth, 0, engineStartSeconds+0.25)
	late, _ := engineSound(50, drive.MaxHealth, 0, 10)
	if !(early > 0 && early < late) {
		t.Errorf("the engine should fade in as it catches: %v then %v", early, late)
	}
}

func TestCrowdAddsUpNearbyVehiclesOfAKind(t *testing.T) {
	t.Parallel()

	ear := listener{x: 0, y: 0, interior: -1}
	any := func(drive.Vehicle) bool { return true }
	if g, p := crowd(nil, any, ear, 300); g != 0 || p != 0 {
		t.Errorf("an empty road = %v, %v", g, p)
	}
	near := []drive.Vehicle{{X: 50, Y: 0}}
	far := []drive.Vehicle{{X: 250, Y: 0}}
	gn, pn := crowd(near, any, ear, 300)
	gf, _ := crowd(far, any, ear, 300)
	if !(gn > gf && gf > 0) {
		t.Errorf("a near car (%v) should be louder than a far one (%v)", gn, gf)
	}
	if pn <= 0 {
		t.Errorf("a car on the right pans %v", pn)
	}
	if g, _ := crowd([]drive.Vehicle{{X: 400}}, any, ear, 300); g != 0 {
		t.Error("a car out of range was heard")
	}
	many := make([]drive.Vehicle, 20)
	if g, _ := crowd(many, any, ear, 300); g != 1 {
		t.Errorf("a crowd on top of the listener = %v, want capped at 1", g)
	}
	two := []drive.Vehicle{{X: -100}, {X: 100}}
	if _, p := crowd(two, any, ear, 300); math.Abs(p) > 1e-9 {
		t.Errorf("cars on both sides pan to %v, want the middle", p)
	}
	cop := []drive.Vehicle{{X: 10, Cop: true}, {X: 10, Cop: true, Wreck: true}, {X: 10, Cop: true, Empty: true}, {X: 10}}
	if g, _ := crowd(cop, policeCar, ear, 300); g <= 0 || g > 0.99 {
		t.Errorf("only the one running police car should count: %v", g)
	}
}

// pull reads the mixer's output and reports the loudest sample.
func loudest(s *soundSystem, frames int) float64 {
	buf := make([]byte, frames*8)
	_, _ = s.mixer.Read(buf)
	best := 0.0
	for i := 0; i < frames*2; i++ {
		best = math.Max(best, math.Abs(float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i*4:])))))
	}
	return best
}

func newTestSound() (*soundSystem, *Game) {
	g := newMenuTestGame()
	g.mode = screenPlaying
	g.sound = newMixerSystem(g.sim.City())
	return g.sound, g
}

func TestSoundsAreHeardNearbyAndNotFarAway(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	ear := g.listener()
	s.play(cue{id: sfx.Pistol, x: ear.x + 100, y: ear.y}, ear)
	if s.mixer.Active() != 1 {
		t.Fatal("a nearby shot was not played")
	}
	if loudest(s, 2000) < 0.05 {
		t.Error("a nearby shot is silent")
	}
	s.play(cue{id: sfx.Explosion, x: ear.x + 5000, y: ear.y}, ear)
	if s.mixer.Active() > 1 {
		t.Error("an explosion across the city was played")
	}
}

func TestCooldownStopsASoundBeingPlayedTwiceAtOnce(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	ear := g.listener()
	here := cue{id: sfx.CarHit, x: ear.x, y: ear.y}
	s.play(here, ear)
	s.play(here, ear)
	if s.mixer.Active() != 1 {
		t.Fatalf("%d car hits played at once, want 1", s.mixer.Active())
	}
	for range 10 {
		s.tick()
	}
	s.play(here, ear)
	if s.mixer.Active() != 2 {
		t.Errorf("after the cooldown there should be a second hit: %d", s.mixer.Active())
	}
}

func TestMuteSilencesEverythingAndUnmuteBringsItBack(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	ear := g.listener()
	s.toggleMute()
	s.play(cue{id: sfx.Pistol, x: ear.x, y: ear.y}, ear)
	s.beep(sfx.UIMove)
	if s.mixer.Active() != 0 {
		t.Errorf("%d sounds played while muted", s.mixer.Active())
	}
	s.toggleMute()
	if s.mixer.Active() != 1 {
		t.Errorf("unmuting should chime once, got %d sounds", s.mixer.Active())
	}
}

func TestSoundsThroughAWallAreQuieterAndDuller(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	interiors := g.sim.City().Interiors
	in := interiors[0]
	inside := listener{x: float64(in.Building.Min.X + in.Building.Dx()/2), y: float64(in.Building.Min.Y + in.Building.Dy()/2), interior: 0}
	outside := listener{x: inside.x, y: inside.y, interior: -1}
	source := cue{id: sfx.Pistol, x: inside.x + 40, y: inside.y}
	clearGain, _, clearMuffle, _ := s.place(source, inside)
	if clearMuffle != 0 {
		t.Errorf("a sound in the same room is muffled by %v", clearMuffle)
	}
	wallGain, _, wallMuffle, ok := s.place(source, outside)
	if !ok || wallMuffle <= 0 || wallGain >= clearGain {
		t.Errorf("a sound heard through the wall: gain %v (clear %v) muffle %v", wallGain, clearGain, wallMuffle)
	}
	out := cue{id: sfx.Pistol, x: inside.x + 40, y: inside.y + float64(in.Building.Dy())}
	if _, _, muffle, _ := s.place(out, inside); muffle <= 0 {
		t.Error("a shot outside should sound muffled from inside")
	}
	if _, _, muffle, _ := s.place(cue{id: sfx.UIMove}, inside); muffle != 0 {
		t.Error("the interface should never be muffled")
	}
}

func TestEngineFollowsTheCarAndStopsOnFoot(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	for range 90 {
		g.sim.Step(drive.Input{Throttle: 1})
		g.updateSound()
	}
	if s.engine == nil || !s.engine.Playing() {
		t.Fatal("no engine while driving")
	}
	if loudest(s, 4000) < 0.05 {
		t.Error("the engine is silent")
	}
	s.pause()
	if s.engine != nil || s.mixer.Active() != 0 {
		t.Error("pausing should end the loops")
	}
	g.updateSound()
	if s.engine == nil {
		t.Error("unpausing should bring the engine back")
	}
}

func TestOnlyAWantedPlayerHearsSirens(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	for range 60 {
		g.sim.Step(drive.Input{})
		g.updateSound()
	}
	if s.siren != nil {
		t.Error("a siren wails for an innocent player")
	}
}

func TestReadingTheMixerNeverGoesOverFullScale(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	ear := g.listener()
	for id := sfx.ID(0); id < sfx.Count; id++ {
		s.play(cue{id: id, x: ear.x, y: ear.y}, ear)
		s.tick()
		if peak := loudest(s, 500); peak > 1 {
			t.Fatalf("%v pushed the mix to %v", id, peak)
		}
	}
}

func TestSquealSoundFollowsTheSkid(t *testing.T) {
	t.Parallel()

	if gain, _ := squealSound(0, drive.MaxSpeed); gain != 0 {
		t.Errorf("gripping tyres squeal at %.2f", gain)
	}
	light, _ := squealSound(0.2, 80)
	hard, _ := squealSound(1, 80)
	if !(light > 0 && hard > light && hard <= 1) {
		t.Errorf("squeal gain %.2f for a light skid and %.2f for a hard one, want it louder when harder and within 1", light, hard)
	}
	slowGain, slowPitch := squealSound(1, 30)
	fastGain, fastPitch := squealSound(1, drive.MaxSpeed)
	if fastGain <= slowGain || fastPitch <= slowPitch {
		t.Errorf("a fast skid (%.2f, %.2f) should be louder and higher than a slow one (%.2f, %.2f)", fastGain, fastPitch, slowGain, slowPitch)
	}
}

func TestTyresSquealAndMarkTheRoadOnlyWhileScrubbing(t *testing.T) {
	t.Parallel()

	s, g := newTestSound()
	tick := func(input drive.Input) {
		g.sim.Step(input)
		g.updateSound()
		g.updateSkids()
	}
	for range 3 * drive.TicksPerSecond {
		tick(drive.Input{Throttle: 1})
	}
	if s.squeal != nil || len(g.skids.segments) != 0 {
		t.Fatal("tyres that grip should neither squeal nor leave marks")
	}
	for range 15 {
		tick(drive.Input{Handbrake: true})
	}
	if s.squeal == nil || !s.squeal.Playing() {
		t.Fatal("locked rear wheels on a moving car did not squeal")
	}
	if loudest(s, 4000) < 0.05 {
		t.Error("the squeal is silent")
	}
	if len(g.skids.segments) == 0 {
		t.Error("locked rear wheels left no marks")
	}
	tick(drive.Input{})
	if s.squeal != nil {
		t.Error("the squeal should stop as soon as the wheels are free")
	}
	s.pause()
	if s.squeal != nil {
		t.Error("pausing should end the squeal")
	}
}
