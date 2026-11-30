package game

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

// soundSpec is how a sound behaves in the game.
type soundSpec struct {
	gain float64 // Its volume when heard from beside it.
	// reach is how far away it can be heard, in world pixels. Zero means it is heard the same wherever it is: the
	// player's own doing, or the interface.
	reach    float64
	priority int     // What the mixer keeps when it is full.
	cooldown float64 // The shortest time between two plays, so a burst of events is not a wall of noise.
}

var soundSpecs = [sfx.Count]soundSpec{
	sfx.Pistol:       {0.8, 800, 6, 0},
	sfx.SMG:          {0.65, 800, 6, 0.04},
	sfx.Shotgun:      {0.9, 1000, 7, 0},
	sfx.Ricochet:     {0.45, 450, 3, 0.05},
	sfx.BodyHit:      {0.6, 400, 4, 0.05},
	sfx.CarHit:       {0.5, 500, 4, 0.05},
	sfx.Explosion:    {1, 1600, 9, 0.1},
	sfx.CrashLight:   {0.7, 700, 6, 0.1},
	sfx.CrashHeavy:   {0.9, 800, 7, 0.1},
	sfx.Coin:         {0.5, 0, 8, 0.08},
	sfx.CoinBig:      {0.55, 0, 8, 0.2},
	sfx.Register:     {0.55, 0, 8, 0.1},
	sfx.Deny:         {0.5, 0, 8, 0.1},
	sfx.Heal:         {0.5, 0, 8, 0.2},
	sfx.Loot:         {0.6, 0, 7, 0.1},
	sfx.DoorOpen:     {0.6, 350, 5, 0.2},
	sfx.DoorClose:    {0.6, 350, 5, 0.2},
	sfx.ShopBell:     {0.45, 0, 5, 0.5},
	sfx.FootPavement: {0.35, 170, 1, 0.12},
	sfx.FootWood:     {0.4, 170, 1, 0.12},
	sfx.FootCarpet:   {0.4, 170, 1, 0.12},
	sfx.FootSand:     {0.3, 170, 1, 0.12},
	sfx.Splash:       {0.7, 500, 5, 0.1},
	sfx.EngineLoop:   {0.6, 0, 6, 0},
	sfx.EngineStart:  {0.6, 0, 6, 0.5},
	sfx.SirenLoop:    {0.5, 900, 6, 0},
	sfx.PhoneRing:    {0.55, ringAudible, 6, 0},
	sfx.JinglePass:   {0.6, 0, 8, 0},
	sfx.JingleFail:   {0.6, 0, 8, 0},
	sfx.UIMove:       {0.5, 0, 8, 0.03},
	sfx.UISelect:     {0.55, 0, 8, 0.05},
	sfx.UIBack:       {0.5, 0, 8, 0.05},
	sfx.WeaponSwitch: {0.6, 0, 7, 0.1},
	sfx.DryClick:     {0.6, 0, 7, 0.1},
	sfx.Switch:       {0.6, 0, 7, 0.1},
	sfx.Crackle:      {0.5, 350, 1, 0.12},
	sfx.Screech:      {0.5, 500, 4, 0.6},
	sfx.Thump:        {0.7, 400, 5, 0.1},
	sfx.Wasted:       {0.8, 0, 9, 0},
	sfx.Busted:       {0.8, 0, 9, 0},
	sfx.SquealLoop:   {0.45, 0, 6, 0},
}

const (
	// ringAudible is how far away a ringing phone can be heard.
	ringAudible = 600.0
	// panSpan is how far to one side a sound is before it is all in that speaker, and maxPan how far over it goes.
	panSpan, maxPan = 260.0, 0.8
	// A sound in another room, or outside when the player is in, is quieter and duller.
	wallMuffle, wallGain = 0.85, 0.5
	// footstepLength is how far the player walks between footsteps.
	footstepLength = 19.0
	// hardBraking is the speed above which standing on the brakes makes the tyres scream.
	hardBraking = 80.0
	// heavyCrash is the speed above which a collision is a smash rather than a bump.
	heavyCrash = 80.0
	// The hum of the traffic around the player, and how far off a car adds to it.
	trafficReach, trafficGain = 300.0, 0.3
	engineStartSeconds        = 1.2 // The engine starts to be heard this long after the player gets in.
	crackleReach              = 400.0
)

// cue is a sound asked for, and where it happened.
type cue struct {
	id    sfx.ID
	x, y  float64
	gain  float64 // A share of the sound's usual volume; zero means all of it.
	pitch float64 // Zero means as recorded.
}

// listener is where the sounds are heard from: the player.
type listener struct {
	x, y     float64
	interior int // The building the player is in, or -1.
}

// spatialize turns a sound's position into how loud it is and where in the stereo field it sits.
func spatialize(lx, ly, sx, sy, reach float64) (gain, pan float64) {
	dx, dy := sx-lx, sy-ly
	distance := math.Hypot(dx, dy)
	if distance >= reach {
		return 0, 0
	}
	closeness := 1 - distance/reach
	return closeness * closeness, math.Max(-1, math.Min(1, dx/panSpan)) * maxPan
}

// soundSystem plays the game's sound effects. A nil system is a silent one, so the game runs without sound where there
// is no audio device and in tests.
type soundSystem struct {
	mixer      *sfx.Mixer
	bank       *sfx.Bank
	player     *audio.Player
	music      *audio.Player // The background music, or nil if it could not be started.
	interiorAt func(x, y float64) (int, bool)
	rng        *rand.Rand
	muted      bool
	clock      float64
	played     [sfx.Count]float64 // When each sound last played.
	engineAge  float64            // Seconds since the player got into a car.
	watch      soundWatch
	engine     *sfx.Voice
	traffic    *sfx.Voice
	siren      *sfx.Voice
	ring       *sfx.Voice
	squeal     *sfx.Voice
}

// newSoundSystem opens the audio output and starts the mixer feeding it. It returns nil if there is no output.
func newSoundSystem(ctx *audio.Context, city drive.City) *soundSystem {
	if ctx == nil {
		return nil
	}
	s := newMixerSystem(city)
	player, err := ctx.NewPlayerF32(s.mixer)
	if err != nil {
		return nil
	}
	player.SetBufferSize(60 * time.Millisecond)
	player.Play()
	s.player = player
	s.music = startMusic(ctx)
	return s
}

// newMixerSystem is a sound system that plays into a mixer and nothing else, for tests to listen to.
func newMixerSystem(city drive.City) *soundSystem {
	s := &soundSystem{
		mixer:      sfx.NewMixer(),
		bank:       sfx.NewBank(),
		interiorAt: city.InteriorAt,
		rng:        rand.New(rand.NewPCG(7, 11)),
		engineAge:  math.Inf(1),
	}
	for i := range s.played {
		s.played[i] = math.Inf(-1)
	}
	return s
}

// tick moves the clock the cooldowns run on.
func (s *soundSystem) tick() {
	if s != nil {
		s.clock += 1.0 / drive.TicksPerSecond
		s.engineAge += 1.0 / drive.TicksPerSecond
	}
}

// place works out how a cue sounds from where the listener is.
func (s *soundSystem) place(c cue, ear listener) (gain, pan, muffle float64, audible bool) {
	spec := soundSpecs[c.id]
	gain = spec.gain
	if c.gain > 0 {
		gain *= c.gain
	}
	if spec.reach == 0 {
		return gain, 0, 0, gain > 0
	}
	near, pan := spatialize(ear.x, ear.y, c.x, c.y, spec.reach)
	if near < 0.003 {
		return 0, 0, 0, false
	}
	gain *= near
	if s.interiorOf(c.x, c.y) != ear.interior {
		gain, muffle = gain*wallGain, wallMuffle
	}
	return gain, pan, muffle, true
}

// interiorOf is the building a point is in, or -1.
func (s *soundSystem) interiorOf(x, y float64) int {
	if index, inside := s.interiorAt(x, y); inside {
		return index
	}
	return -1
}

// play makes a sound, if it can be heard and has not just been heard.
func (s *soundSystem) play(c cue, ear listener) {
	if s == nil || s.muted {
		return
	}
	spec := soundSpecs[c.id]
	if s.clock-s.played[c.id] < spec.cooldown {
		return
	}
	gain, pan, muffle, audible := s.place(c, ear)
	if !audible {
		return
	}
	s.played[c.id] = s.clock
	pitch := c.pitch
	if pitch == 0 {
		pitch = 1
	}
	if spec.reach > 0 {
		pitch *= 1 + (s.rng.Float64()-0.5)*0.08
	}
	sound := s.bank.Sound(c.id, s.rng.IntN(1<<16))
	s.mixer.Play(sound, sfx.Options{Gain: gain, Pan: pan, Pitch: pitch, Muffle: muffle, Priority: spec.priority})
}

// beep plays a sound that is heard the same wherever the player is: the interface, mostly.
func (s *soundSystem) beep(id sfx.ID) { s.play(cue{id: id}, listener{interior: -1}) }

// toggleMute turns all sound off, or back on.
func (s *soundSystem) toggleMute() {
	if s == nil {
		return
	}
	s.muted = !s.muted
	if s.muted {
		s.mixer.SetMaster(0)
		s.stopLoops()
		if s.music != nil {
			s.music.Pause()
		}
		return
	}
	s.mixer.SetMaster(1)
	if s.music != nil {
		s.music.Play()
	}
	s.beep(sfx.UISelect)
}

// pause silences the sounds that go on and on, for when the world stands still.
func (s *soundSystem) pause() {
	if s != nil {
		s.stopLoops()
	}
}

func (s *soundSystem) stopLoops() {
	for _, voice := range []**sfx.Voice{&s.engine, &s.traffic, &s.siren, &s.ring, &s.squeal} {
		if *voice != nil {
			(*voice).Stop()
			*voice = nil
		}
	}
}

// reset forgets what the last tick looked like, so starting over is not heard as a lot of things happening at once.
func (s *soundSystem) reset() {
	if s != nil {
		s.watch = soundWatch{}
		s.stopLoops()
	}
}

// getIn is the sound of the player starting a car.
func (s *soundSystem) getIn() {
	if s != nil {
		s.engineAge = 0
		s.beep(sfx.EngineStart)
	}
}

// loop keeps a continuous sound going at the volume, pan and pitch it should have now, and ends it when it should be
// silent.
func (s *soundSystem) loop(voice **sfx.Voice, id sfx.ID, gain, pan, pitch, muffle float64) {
	if gain < 0.002 || s.muted {
		if *voice != nil {
			(*voice).Stop()
			*voice = nil
		}
		return
	}
	if *voice == nil || !(*voice).Playing() {
		*voice = s.mixer.Play(s.bank.Sound(id, 0), sfx.Options{Gain: gain, Pan: pan, Pitch: pitch, Muffle: muffle, Priority: soundSpecs[id].priority, Loop: true})
		return
	}
	(*voice).Steer(gain, pan, pitch, muffle)
}

// engineSound is how loud and how high the player's engine is at a speed. An engine that has not caught yet, or is
// ruined or underwater, is silent.
func engineSound(speed, health, sinking, age float64) (gain, pitch float64) {
	if health <= 0 {
		return 0, 1
	}
	ratio := math.Min(1, math.Abs(speed)/drive.MaxSpeed)
	started := math.Max(0, math.Min(1, (age-engineStartSeconds)/0.5))
	gain = (0.3 + 0.35*ratio) * started * (1 - math.Min(1, sinking))
	return gain, 0.8 + 1.7*ratio
}

// squealSound is how loud and how high the player's tyres sound when they scrub the road: a harder skid is louder, and
// a faster car's squeal is higher.
func squealSound(skid, pace float64) (gain, pitch float64) {
	if skid <= 0 {
		return 0, 1
	}
	ratio := math.Min(1, pace/drive.MaxSpeed)
	return math.Sqrt(math.Min(1, skid)) * (0.5 + 0.5*ratio), 0.85 + 0.45*ratio
}

// crowd adds up the vehicles of a kind near the listener into one sound: how loud, and where it seems to come from.
func crowd(vehicles []drive.Vehicle, keep func(drive.Vehicle) bool, ear listener, reach float64) (gain, pan float64) {
	var total, weighted float64
	for _, v := range vehicles {
		if !keep(v) {
			continue
		}
		near, p := spatialize(ear.x, ear.y, v.X, v.Y, reach)
		total += near
		weighted += near * p
	}
	if total == 0 {
		return 0, 0
	}
	return math.Min(1, total), weighted / total
}

// moving is a car that is on the road and running, rather than burnt out or left behind.
func moving(v drive.Vehicle) bool { return !v.Wreck && !v.Empty }

func policeCar(v drive.Vehicle) bool { return v.Cop && moving(v) }

// updateLoops steers the sounds that go on while the world does: the engine, the tyres, the traffic, the siren and the
// phone.
func (g *Game) updateLoops(ear listener) {
	s := g.sound
	dead := false
	if wasted, _ := g.sim.Wasted(); wasted {
		dead = true
	}
	if busted, _ := g.sim.Busted(); busted {
		dead = true
	}
	muffle, hush := 0.0, 1.0
	if ear.interior >= 0 {
		muffle, hush = wallMuffle, wallGain
	}

	engineGain, enginePitch := 0.0, 1.0
	if !g.sim.OnFoot() && !dead {
		engineGain, enginePitch = engineSound(g.sim.Speed(), g.sim.CarHealth(), g.sim.Sinking(), s.engineAge)
	}
	s.loop(&s.engine, sfx.EngineLoop, engineGain*soundSpecs[sfx.EngineLoop].gain, 0, enginePitch, 0)

	squealGain, squealPitch := 0.0, 1.0
	if !g.sim.OnFoot() && !dead && g.carOnRoad() {
		car := g.sim.Car()
		squealGain, squealPitch = squealSound(car.Skid(), car.Pace())
	}
	s.loop(&s.squeal, sfx.SquealLoop, squealGain*soundSpecs[sfx.SquealLoop].gain, 0, squealPitch, 0)

	traffic := g.sim.Traffic()
	gain, pan := crowd(traffic, moving, ear, trafficReach)
	s.loop(&s.traffic, sfx.EngineLoop, gain*trafficGain*hush, pan, 0.95, muffle)

	sirenGain, sirenPan := 0.0, 0.0
	if g.sim.Wanted().Stars > 0 && !dead {
		sirenGain, sirenPan = crowd(traffic, policeCar, ear, soundSpecs[sfx.SirenLoop].reach)
	}
	s.loop(&s.siren, sfx.SirenLoop, sirenGain*soundSpecs[sfx.SirenLoop].gain*hush, sirenPan, 1, muffle)

	ringGain, ringPan, ringMuffle := 0.0, 0.0, 0.0
	if booth, ringing := g.sim.Ringing(); ringing {
		bx, by := g.sim.City().Booths[booth].Centre()
		var audible bool
		ringGain, ringPan, ringMuffle, audible = s.place(cue{id: sfx.PhoneRing, x: bx, y: by}, ear)
		if !audible {
			ringGain = 0
		}
	}
	s.loop(&s.ring, sfx.PhoneRing, ringGain, ringPan, 1, ringMuffle)
}

// listener is where the player is, for hearing from.
func (g *Game) listener() listener {
	view := g.sim.Viewpoint()
	interior, inside := g.sim.Inside()
	if !inside {
		interior = -1
	}
	return listener{x: view.X, y: view.Y, interior: interior}
}

// updateSound plays this tick's sounds. It runs after the simulation has stepped, while the world is going.
func (g *Game) updateSound() {
	s := g.sound
	if s == nil {
		return
	}
	s.tick()
	ear := g.listener()
	cues := g.eventCues()
	cues = append(cues, s.watch.cues(g.soundSnapshot(ear))...)
	cues = append(cues, g.fireCrackles(ear)...)
	for _, c := range cues {
		if c.id == sfx.EngineStart {
			s.getIn()
			continue
		}
		s.play(c, ear)
	}
	g.updateLoops(ear)
}

// fireCrackles makes burning cars crackle: one of those in earshot, now and then.
func (g *Game) fireCrackles(ear listener) []cue {
	var burning []cue
	if _, onFire := g.sim.CarBurning(); onFire && !g.sim.OnFoot() {
		burning = append(burning, cue{id: sfx.Crackle, x: ear.x, y: ear.y})
	}
	for _, list := range [][]drive.Vehicle{g.sim.Traffic(), g.sim.Parked()} {
		for _, v := range list {
			if v.Burning() && math.Hypot(v.X-ear.x, v.Y-ear.y) < crackleReach {
				burning = append(burning, cue{id: sfx.Crackle, x: v.X, y: v.Y})
			}
		}
	}
	if len(burning) == 0 {
		return nil
	}
	return []cue{burning[g.sound.rng.IntN(len(burning))]}
}

// dryFire reports whether the trigger was just pulled on a gun with nothing in it.
func (g *Game) dryFire(triggerPulled bool) bool {
	weapon := g.sim.Weapon()
	return triggerPulled && g.sim.OnFoot() && weapon != drive.WeaponNone && g.sim.Ammo(weapon) == 0
}

// soundDeath plays the sting for a life that has just ended, if it just did.
func (g *Game) soundDeath(justEnded bool) {
	if !justEnded {
		return
	}
	if wasted, _ := g.sim.Wasted(); wasted {
		g.sound.beep(sfx.Wasted)
		return
	}
	g.sound.beep(sfx.Busted)
}

// soundSale is the till if the shopkeeper made a sale, or a buzz if not.
func (g *Game) soundSale(sold bool, purchases []drive.Purchase, heals []drive.Heal) {
	if !sold {
		g.sound.beep(sfx.Deny)
		return
	}
	for _, c := range purchaseCues(purchases, heals, nil) {
		g.sound.beep(c.id)
	}
}
