package sfx

import (
	"math"
	"sync"
)

// ID names a sound effect.
type ID int

const (
	Pistol ID = iota
	SMG
	Shotgun
	Ricochet
	BodyHit
	CarHit
	Explosion
	CrashLight
	CrashHeavy
	Coin
	CoinBig
	Register
	Deny
	Heal
	Loot
	DoorOpen
	DoorClose
	ShopBell
	FootPavement
	FootWood
	FootCarpet
	FootSand
	Splash
	EngineLoop
	EngineStart
	SirenLoop
	PhoneRing
	JinglePass
	JingleFail
	UIMove
	UISelect
	UIBack
	WeaponSwitch
	DryClick
	Switch
	Crackle
	Screech
	Thump
	Wasted
	Busted
	SquealLoop
	Count
)

var names = [Count]string{
	Pistol: "pistol", SMG: "smg", Shotgun: "shotgun", Ricochet: "ricochet", BodyHit: "body-hit", CarHit: "car-hit",
	Explosion: "explosion", CrashLight: "crash-light", CrashHeavy: "crash-heavy", Coin: "coin", CoinBig: "coin-big",
	Register: "register", Deny: "deny", Heal: "heal", Loot: "loot", DoorOpen: "door-open", DoorClose: "door-close",
	ShopBell: "shop-bell", FootPavement: "foot-pavement", FootWood: "foot-wood", FootCarpet: "foot-carpet",
	FootSand: "foot-sand", Splash: "splash", EngineLoop: "engine-loop", EngineStart: "engine-start",
	SirenLoop: "siren-loop", PhoneRing: "phone-ring", JinglePass: "jingle-pass", JingleFail: "jingle-fail",
	UIMove: "ui-move", UISelect: "ui-select", UIBack: "ui-back", WeaponSwitch: "weapon-switch", DryClick: "dry-click",
	Switch: "switch", Crackle: "crackle", Screech: "screech", Thump: "thump", Wasted: "wasted", Busted: "busted",
	SquealLoop: "squeal-loop",
}

func (id ID) String() string {
	if id < 0 || id >= Count {
		return "unknown"
	}
	return names[id]
}

// Sound is a mono recording, at SampleRate, that is either played once or looped for as long as it is wanted.
type Sound struct {
	Name string
	Data []float32
	Loop bool
}

// Seconds is how long the sound lasts.
func (s *Sound) Seconds() float64 { return float64(len(s.Data)) / SampleRate }

// Bank holds every sound effect, built once. Sounds that are heard often come in a few variants so they do not sound
// like a stuck record.
type Bank struct{ sounds [Count][]*Sound }

// NewBank builds every sound, each on its own goroutine: the sounds do not depend on one another, and each is made the
// same way every time.
func NewBank() *Bank {
	type recipe struct {
		id       ID
		loop     bool
		variants [][]float32
	}
	build := func(id ID, loop bool, produce func() [][]float32) func() recipe {
		return func() recipe { return recipe{id, loop, produce()} }
	}
	one := func(f func() []float32) func() [][]float32 { return func() [][]float32 { return [][]float32{f()} } }
	many := func(fs ...func() []float32) func() [][]float32 {
		return func() [][]float32 {
			out := make([][]float32, len(fs))
			for i, f := range fs {
				out[i] = f()
			}
			return out
		}
	}
	at := func(f func(uint64) []float32, seeds ...uint64) []func() []float32 {
		fs := make([]func() []float32, len(seeds))
		for i, seed := range seeds {
			fs[i] = func() []float32 { return f(seed) }
		}
		return fs
	}
	foot := func(params ...[5]float64) func() [][]float32 {
		fs := make([]func() []float32, len(params))
		for i, p := range params {
			fs[i] = func() []float32 { return footstep(uint64(p[0]), p[1], p[2], p[3], p[4]) }
		}
		return many(fs...)
	}
	recipes := []func() recipe{
		build(Pistol, false, one(pistol)),
		build(SMG, false, one(smg)),
		build(Shotgun, false, one(shotgun)),
		build(Ricochet, false, many(at(ricochet, 1, 2, 3)...)),
		build(BodyHit, false, many(func() []float32 { return thump(1, 0.16, 150, 70, 0.04, 0.8) }, func() []float32 { return thump(2, 0.16, 135, 65, 0.045, 0.8) })),
		build(CarHit, false, one(carHit)),
		build(Explosion, false, one(explosion)),
		build(CrashLight, false, one(func() []float32 { return crash(1, 0.55, false) })),
		build(CrashHeavy, false, one(func() []float32 { return crash(2, 1.2, true) })),
		build(Coin, false, one(func() []float32 { return coin(false) })),
		build(CoinBig, false, one(func() []float32 { return coin(true) })),
		build(Register, false, one(register)),
		build(Deny, false, one(deny)),
		build(Heal, false, one(heal)),
		build(Loot, false, one(loot)),
		build(DoorOpen, false, one(func() []float32 { return door(1, true) })),
		build(DoorClose, false, one(func() []float32 { return door(2, false) })),
		build(ShopBell, false, one(shopBell)),
		build(FootPavement, false, foot([5]float64{1, 95, 1800, 0.022, 0.5}, [5]float64{2, 102, 1700, 0.024, 0.45}, [5]float64{3, 90, 1900, 0.021, 0.55})),
		build(FootWood, false, foot([5]float64{4, 150, 1300, 0.032, 0.35}, [5]float64{5, 165, 1250, 0.03, 0.3}, [5]float64{6, 140, 1350, 0.034, 0.38})),
		build(FootCarpet, false, foot([5]float64{7, 70, 520, 0.04, 0}, [5]float64{8, 76, 500, 0.042, 0}, [5]float64{9, 66, 540, 0.038, 0})),
		build(FootSand, false, many(at(sandStep, 1, 2, 3)...)),
		build(Splash, false, one(splash)),
		build(EngineLoop, true, one(engineLoop)),
		build(EngineStart, false, one(engineStart)),
		build(SirenLoop, true, one(sirenLoop)),
		build(PhoneRing, true, one(phoneRing)),
		build(JinglePass, false, one(func() []float32 {
			return jingle([]note{{523.25, 0.09}, {659.25, 0.09}, {783.99, 0.09}, {1046.5, 0.5}}, 0.3)
		})),
		build(JingleFail, false, one(func() []float32 { return jingle([]note{{392, 0.15}, {311.13, 0.15}, {261.63, 0.55}}, 0.12) })),
		build(UIMove, false, one(func() []float32 { return blip(0.07, 880) })),
		build(UISelect, false, one(func() []float32 { return blip(0.07, 660, 990) })),
		build(UIBack, false, one(func() []float32 { return blip(0.07, 440, 330) })),
		build(WeaponSwitch, false, one(weaponSwitch)),
		build(DryClick, false, one(dryClick)),
		build(Switch, false, one(switchClick)),
		build(Crackle, false, many(at(crackle, 1, 2, 3)...)),
		build(Screech, false, one(screech)),
		build(Thump, false, one(func() []float32 { return thump(3, 0.22, 110, 50, 0.07, 1) })),
		build(Wasted, false, one(wasted)),
		build(Busted, false, one(busted)),
		build(SquealLoop, true, one(squealLoop)),
	}
	made := make([]recipe, len(recipes))
	var wg sync.WaitGroup
	for i, r := range recipes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			made[i] = r()
		}()
	}
	wg.Wait()
	b := &Bank{}
	for _, r := range made {
		for i, data := range r.variants {
			name := names[r.id]
			if len(r.variants) > 1 {
				name += string(rune('a' + i))
			}
			b.sounds[r.id] = append(b.sounds[r.id], &Sound{Name: name, Data: data, Loop: r.loop})
		}
	}
	return b
}

// Variants is how many versions of a sound there are.
func (b *Bank) Variants(id ID) int { return len(b.sounds[id]) }

// Sound returns one version of a sound; any number picks one.
func (b *Bank) Sound(id ID, variant int) *Sound {
	list := b.sounds[id]
	if len(list) == 0 {
		return nil
	}
	if variant < 0 {
		variant = -variant
	}
	return list[variant%len(list)]
}

type gunSpec struct {
	seconds, crack, bodyHz, bodyTau, bodyGain float64
	thumpFrom, thumpTo, thumpTau, thumpGain   float64
	tailTau, tail                             float64
}

// gun is a shot: a sharp crack, the body of the bang, a low thump that sags in pitch and the room ringing after.
func gun(seed uint64, g gunSpec) []float32 {
	n := newNoise(seed)
	crack := newOnePole(2200)
	body := bandpass(g.bodyHz, 0.9)
	tail := newOnePole(1000)
	phase := 0.0
	data := render(g.seconds, func(t float64) float64 {
		x := n.white()
		phase += 2 * math.Pi * (g.thumpTo + (g.thumpFrom-g.thumpTo)*decay(t, 0.03)) / SampleRate
		v := g.crack*crack.high(x)*decay(t, 0.009) +
			g.bodyGain*2*body.tick(x)*decay(t, g.bodyTau) +
			g.thumpGain*math.Sin(phase)*decay(t, g.thumpTau) +
			g.tail*3*tail.low(x)*decay(t, g.tailTau)
		return soft(v, 1.6)
	})
	return declick(normalize(data, 0.9))
}

func pistol() []float32 {
	return gun(1, gunSpec{seconds: 0.5, crack: 1.4, bodyHz: 1100, bodyTau: 0.035, bodyGain: 1,
		thumpFrom: 220, thumpTo: 70, thumpTau: 0.05, thumpGain: 0.45, tailTau: 0.12, tail: 0.15})
}

func smg() []float32 {
	return gun(2, gunSpec{seconds: 0.22, crack: 1.3, bodyHz: 1500, bodyTau: 0.02, bodyGain: 0.9,
		thumpFrom: 260, thumpTo: 110, thumpTau: 0.03, thumpGain: 0.35, tailTau: 0.07, tail: 0.1})
}

func shotgun() []float32 {
	return gun(3, gunSpec{seconds: 0.9, crack: 1.2, bodyHz: 700, bodyTau: 0.07, bodyGain: 1,
		thumpFrom: 150, thumpTo: 45, thumpTau: 0.12, thumpGain: 1, tailTau: 0.28, tail: 0.3})
}

// ricochet is a round whining off stone: a spit of noise and a ping that bends.
func ricochet(seed uint64) []float32 {
	n := newNoise(20 + seed)
	hp := newOnePole(2500)
	base := 2300 + 450*float64(seed)
	phase := 0.0
	return declick(normalize(render(0.3, func(t float64) float64 {
		phase += 2 * math.Pi * (base*0.7 + base*0.5*decay(t, 0.05)) / SampleRate
		return 0.6*hp.high(n.white())*decay(t, 0.006) + 0.5*math.Sin(phase)*decay(t, 0.07)*attack(t, 0.001)
	}), 0.8))
}

// thump is a soft heavy blow: a low note that falls in pitch and a puff of dull noise.
func thump(seed uint64, seconds, from, to, tau, noiseAmount float64) []float32 {
	n := newNoise(30 + seed)
	lp := newOnePole(450)
	phase := 0.0
	return declick(normalize(render(seconds, func(t float64) float64 {
		phase += 2 * math.Pi * (to + (from-to)*decay(t, 0.025)) / SampleRate
		return math.Sin(phase)*decay(t, tau)*attack(t, 0.001) + noiseAmount*2*lp.low(n.white())*decay(t, tau*0.6)
	}), 0.85))
}

// metal is a clang: inharmonic partials that die at different speeds.
func metal(t float64, freqs []float64, tau float64) float64 {
	sum := 0.0
	for i, f := range freqs {
		sum += math.Sin(2*math.Pi*f*t) * decay(t, tau/(1+0.35*float64(i))) / (1 + 0.5*float64(i))
	}
	return sum
}

func carHit() []float32 {
	n := newNoise(40)
	hp := newOnePole(1800)
	freqs := []float64{520, 790, 1180, 1620, 2300}
	return declick(normalize(render(0.4, func(t float64) float64 {
		return 0.7*metal(t, freqs, 0.09) + 0.5*hp.high(n.white())*decay(t, 0.005)
	}), 0.8))
}

func explosion() []float32 {
	n := newNoise(50)
	lp := newOnePole(2000)
	phase := 0.0
	const seconds = 2.4
	data := render(seconds, func(t float64) float64 {
		x := n.white()
		lp.retune(150 + 1850*decay(t, 0.35))
		body := 5 * lp.low(x) * decay(t, 0.55)
		phase += 2 * math.Pi * (28 + 60*decay(t, 0.25)) / SampleRate
		sub := math.Sin(phase) * decay(t, 0.8) * attack(t, 0.004)
		return soft(body+1.1*sub+0.8*x*decay(t, 0.01), 1.8)
	})
	debris := newNoise(51)
	hp := newOnePole(1200)
	for i := 0; i < 45; i++ {
		at := 0.12 + debris.unit()*1.7
		pop := render(0.02, func(t float64) float64 { return hp.high(debris.white()) * decay(t, 0.004) })
		mixInto(data, pop, at, 0.25*decay(at, 0.9))
	}
	return declick(normalize(data, 0.95))
}

func crash(seed uint64, seconds float64, heavy bool) []float32 {
	n := newNoise(60 + seed)
	lp := newOnePole(1500)
	freqs := []float64{310, 470, 760, 1190}
	noiseTau, thumpTau, metalGain := 0.06, 0.08, 0.35
	if heavy {
		lp.retune(2500)
		noiseTau, thumpTau, metalGain = 0.15, 0.18, 0.5
	}
	phase := 0.0
	data := render(seconds, func(t float64) float64 {
		phase += 2 * math.Pi * (50 + 70*decay(t, 0.03)) / SampleRate
		return math.Sin(phase)*decay(t, thumpTau) + 2.5*lp.low(n.white())*decay(t, noiseTau) +
			metalGain*metal(t, freqs, 0.12)*attack(t, 0.001)
	})
	if heavy {
		glass := newNoise(70)
		for i := 0; i < 14; i++ {
			f := 3000 + glass.unit()*4000
			ping := render(0.12, func(t float64) float64 { return math.Sin(2*math.Pi*f*t) * decay(t, 0.03) })
			mixInto(data, ping, 0.04+glass.unit()*0.6, 0.12)
		}
	}
	return declick(normalize(data, 0.9))
}

func coin(big bool) []float32 {
	notes := []float64{1568, 2093}
	step := 0.07
	if big {
		notes = []float64{1568, 1865, 2093, 2637}
		step = 0.055
	}
	data := make([]float32, int(0.7*SampleRate))
	for i, f := range notes {
		ping := render(0.5, func(t float64) float64 { return bellTone(t, f, 0.16) })
		mixInto(data, ping, float64(i)*step, 1)
	}
	return declick(normalize(data, 0.7))
}

func register() []float32 {
	n := newNoise(80)
	click := bandpass(2200, 2)
	data := render(0.6, func(t float64) float64 {
		return 2 * click.tick(n.white()) * (decay(t, 0.012) + 0.7*decay(math.Max(0, t-0.05), 0.012)*b2f(t >= 0.05))
	})
	bell := render(0.5, func(t float64) float64 { return bellTone(t, 2637, 0.3) })
	mixInto(data, bell, 0.08, 0.5)
	return declick(normalize(data, 0.7))
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// deny is the buzz of a refusal.
func deny() []float32 {
	lp := newOnePole(700)
	return declick(normalize(render(0.28, func(t float64) float64 {
		square := math.Copysign(1, math.Sin(2*math.Pi*140*t))
		return lp.low(square) * (0.6 + 0.4*math.Sin(2*math.Pi*38*t)) * attack(t, 0.004) * decay(math.Max(0, t-0.15), 0.06)
	}), 0.6))
}

func heal() []float32 {
	data := make([]float32, int(0.8*SampleRate))
	for i, f := range []float64{523.25, 659.25, 783.99, 1046.5} {
		tone := render(0.55, func(t float64) float64 {
			return (math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(2*math.Pi*2*f*t) + 0.1*math.Sin(2*math.Pi*f*1.004*t)) *
				decay(t, 0.18) * attack(t, 0.004)
		})
		mixInto(data, tone, float64(i)*0.07, 1)
	}
	return declick(normalize(data, 0.7))
}

func loot() []float32 {
	n := newNoise(90)
	data := make([]float32, int(0.36*SampleRate))
	for i, at := range []float64{0, 0.07, 0.16} {
		rustle := bandpass(3200-300*float64(i), 1.5)
		burst := render(0.1, func(t float64) float64 { return 3 * rustle.tick(n.white()) * decay(t, 0.03) * attack(t, 0.002) })
		mixInto(data, burst, at, 0.8-0.15*float64(i))
	}
	knock := render(0.1, func(t float64) float64 { return math.Sin(2*math.Pi*200*t) * decay(t, 0.025) })
	mixInto(data, knock, 0.16, 0.3)
	return declick(normalize(data, 0.7))
}

// door is a latch and a thump; opening does the latch first, closing the thump.
func door(seed uint64, opening bool) []float32 {
	n := newNoise(100 + seed)
	latch := bandpass(2500, 2)
	data := make([]float32, int(0.45*SampleRate))
	click := render(0.05, func(t float64) float64 { return 3 * latch.tick(n.white()) * decay(t, 0.008) })
	phase := 0.0
	knock := render(0.3, func(t float64) float64 {
		phase += 2 * math.Pi * (70 + 45*decay(t, 0.04)) / SampleRate
		return math.Sin(phase) * decay(t, 0.08)
	})
	if opening {
		mixInto(data, click, 0, 0.8)
		mixInto(data, knock, 0.06, 0.5)
	} else {
		mixInto(data, knock, 0, 1)
		mixInto(data, click, 0.05, 0.5)
	}
	return declick(normalize(data, 0.75))
}

func shopBell() []float32 {
	data := make([]float32, int(1.3*SampleRate))
	for i, f := range []float64{2093, 1568} {
		ring := render(1.1, func(t float64) float64 { return bellTone(t, f, 0.35) })
		mixInto(data, ring, float64(i)*0.22, 1)
	}
	return declick(normalize(data, 0.6))
}

// footstep is a step on a hard or soft floor: a muffled scuff, a low knock and, on hard floors, a click.
func footstep(seed uint64, knockHz, scuffHz, tau, click float64) []float32 {
	n := newNoise(110 + seed)
	scuff := newOnePole(scuffHz)
	hp := newOnePole(2500)
	return declick(normalize(render(0.16, func(t float64) float64 {
		x := n.white()
		return 2*scuff.low(x)*decay(t, tau) + 0.6*math.Sin(2*math.Pi*knockHz*t)*decay(t, tau*1.4)*attack(t, 0.002) +
			click*hp.high(x)*decay(t, 0.004)
	}), 0.5))
}

// sandStep is a soft hiss of grains.
func sandStep(seed uint64) []float32 {
	n := newNoise(120 + seed)
	lp := newOnePole(2600)
	hp := newOnePole(400)
	return declick(normalize(render(0.2, func(t float64) float64 {
		return hp.high(lp.low(n.white())) * attack(t, 0.02) * decay(t, 0.06)
	}), 0.4))
}

func splash() []float32 {
	n := newNoise(130)
	lp := newOnePole(3000)
	hp := newOnePole(300)
	data := render(0.8, func(t float64) float64 {
		lp.retune(800 + 2200*decay(t, 0.2))
		return 3 * hp.high(lp.low(n.white())) * attack(t, 0.02) * decay(t, 0.2)
	})
	bubbles := newNoise(131)
	for i := 0; i < 5; i++ {
		f := 400 + bubbles.unit()*300
		chirp := render(0.09, func(t float64) float64 {
			return math.Sin(2*math.Pi*(f+500*t)*t) * decay(t, 0.03)
		})
		mixInto(data, chirp, 0.05+bubbles.unit()*0.4, 0.2)
	}
	return declick(normalize(data, 0.7))
}

// loopable makes a stretch of noise-like sound repeat seamlessly by cross-fading its end into its start.
func loopable(n, fade int, sample func() float64) []float64 {
	ext := make([]float64, n+fade)
	for i := range ext {
		ext[i] = sample()
	}
	out := make([]float64, n)
	copy(out, ext[:n])
	for i := 0; i < fade; i++ {
		w := float64(i) / float64(fade)
		out[i] = ext[i]*w + ext[n+i]*(1-w)
	}
	return out
}

// harmonicAmplitudes is how strong each overtone of an engine is: falling away with pitch, with a bulge around the sixth
// that gives it body. Index 0 is unused.
func harmonicAmplitudes(count int) []float64 {
	amp := make([]float64, count+1)
	for k := 1; k <= count; k++ {
		amp[k] = (1 + 2*math.Exp(-math.Pow((float64(k)-6)/3, 2))) / float64(k)
	}
	return amp
}

// engineLoop is one second of an idling engine: the firing rate and its overtones, all whole numbers of cycles in the
// second so it repeats without a seam. Played faster, the pitch rises.
func engineLoop() []float32 {
	const f0 = 36.0
	const harmonics = 28
	n := newNoise(140)
	var phase [harmonics + 1]float64
	for k := range phase {
		phase[k] = n.unit() * 2 * math.Pi
	}
	hissLP := newOnePole(500)
	for i := 0; i < 4000; i++ {
		hissLP.low(n.white())
	}
	hiss := loopable(SampleRate, SampleRate/20, func() float64 { return hissLP.low(n.white()) })
	amp := harmonicAmplitudes(harmonics)
	i := 0
	data := render(1, func(t float64) float64 {
		s := 0.0
		for k := 1; k <= harmonics; k++ {
			s += amp[k] * math.Sin(2*math.Pi*float64(k)*f0*t+phase[k])
		}
		s *= 1 + 0.22*math.Sin(2*math.Pi*6*t)
		v := s + 4*hiss[i]
		i++
		return v
	})
	return normalize(data, 0.8)
}

// engineStart is the starter grinding and the engine catching, ending near the idle of engineLoop.
func engineStart() []float32 {
	amp := harmonicAmplitudes(20)
	n := newNoise(150)
	lp := newOnePole(900)
	phase, crankPhase := 0.0, 0.0
	return declick(normalize(render(1.7, func(t float64) float64 {
		var f0, level float64
		if t < 0.75 {
			f0 = 9 + 4*math.Sin(2*math.Pi*3*t)
			level = 0.55
		} else {
			since := t - 0.75
			f0 = 9 + 27*(1-decay(since, 0.22))
			level = 0.55 + 0.45*(1-decay(since, 0.2))
		}
		phase += 2 * math.Pi * f0 / SampleRate
		s := 0.0
		for k := 1; k <= 20; k++ {
			s += math.Sin(float64(k)*phase) * amp[k]
		}
		whirr := 0.0
		if t < 0.8 {
			crankPhase += 2 * math.Pi * 60 / SampleRate
			whirr = 0.5 * lp.low(math.Mod(crankPhase, 2*math.Pi)/math.Pi-1) * (0.6 + 0.4*math.Sin(2*math.Pi*14*t)) * decay(math.Max(0, t-0.7), 0.03)
		}
		return level*s + whirr + 0.3*lp.low(n.white())*level
	}), 0.8))
}

// sirenLoop is a two-second wail. The pitch swings by a whole number of cycles so the loop has no seam.
func sirenLoop() []float32 {
	return normalize(render(2, func(t float64) float64 {
		phi := 2 * math.Pi * (900*t + 350/math.Pi*(1-math.Cos(math.Pi*t)))
		return soft(math.Sin(phi)+0.33*math.Sin(3*phi)+0.2*math.Sin(5*phi), 1.5)
	}), 0.7)
}

// phoneRing is the bell of a telephone: two bursts, then quiet, repeating every three seconds.
func phoneRing() []float32 {
	return normalize(render(3, func(t float64) float64 {
		in := 0.0
		for _, start := range []float64{0, 0.6} {
			if t >= start && t < start+0.4 {
				in = math.Min(1, math.Min((t-start)/0.005, (start+0.4-t)/0.005))
			}
		}
		warble := 0.6 + 0.4*math.Sin(2*math.Pi*25*t)
		return in * warble * (math.Sin(2*math.Pi*1000*t) + 0.3*math.Sin(2*math.Pi*2000*t))
	}), 0.7)
}

type note struct{ freq, seconds float64 }

// jingle plays notes one after the other, each ringing on a little after the next one starts.
func jingle(notes []note, overtone float64) []float32 {
	total := 0.0
	for _, nt := range notes {
		total += nt.seconds
	}
	data := make([]float32, int((total+0.5)*SampleRate))
	at := 0.0
	for _, nt := range notes {
		tone := render(nt.seconds+0.35, func(t float64) float64 {
			return (math.Sin(2*math.Pi*nt.freq*t) + overtone*math.Sin(4*math.Pi*nt.freq*t)) *
				attack(t, 0.006) * decay(math.Max(0, t-nt.seconds), 0.12) * decay(t, 0.5)
		})
		mixInto(data, tone, at, 1)
		at += nt.seconds
	}
	return declick(normalize(data, 0.6))
}

// blip is a short electronic beep, or a few of them in a row at different pitches.
func blip(each float64, freqs ...float64) []float32 {
	data := make([]float32, int(each*float64(len(freqs))*SampleRate)+int(0.03*SampleRate))
	for i, f := range freqs {
		tone := render(each, func(t float64) float64 {
			return math.Sin(2*math.Pi*f*t) * attack(t, 0.003) * decay(t, each*0.5)
		})
		mixInto(data, tone, float64(i)*each, 1)
	}
	return declick(normalize(data, 0.4))
}

func clickNoise(seed uint64, freq, q, tau, seconds float64) []float32 {
	n := newNoise(seed)
	bp := bandpass(freq, q)
	return render(seconds, func(t float64) float64 { return 3 * bp.tick(n.white()) * decay(t, tau) })
}

func weaponSwitch() []float32 {
	data := make([]float32, int(0.14*SampleRate))
	mixInto(data, clickNoise(160, 1800, 2, 0.01, 0.06), 0, 1)
	mixInto(data, clickNoise(161, 900, 2, 0.015, 0.08), 0.045, 1)
	knock := render(0.06, func(t float64) float64 { return math.Sin(2*math.Pi*200*t) * decay(t, 0.015) })
	mixInto(data, knock, 0.045, 0.4)
	return declick(normalize(data, 0.5))
}

func dryClick() []float32 {
	data := clickNoise(170, 2200, 2, 0.006, 0.07)
	knock := render(0.07, func(t float64) float64 { return math.Sin(2*math.Pi*170*t) * decay(t, 0.012) })
	mixInto(data, knock, 0, 0.3)
	return declick(normalize(data, 0.5))
}

func switchClick() []float32 {
	data := make([]float32, int(0.09*SampleRate))
	mixInto(data, clickNoise(180, 3000, 2, 0.005, 0.05), 0, 1)
	mixInto(data, clickNoise(181, 3000, 2, 0.005, 0.05), 0.03, 0.6)
	return declick(normalize(data, 0.4))
}

// crackle is a few pops of burning.
func crackle(seed uint64) []float32 {
	n := newNoise(190 + seed)
	hp := newOnePole(1500)
	data := make([]float32, int(0.2*SampleRate))
	for i := 0; i < 3+int(seed); i++ {
		pop := render(0.03, func(t float64) float64 { return 2 * hp.high(n.white()) * decay(t, 0.003) })
		mixInto(data, pop, n.unit()*0.15, 0.4+0.6*n.unit())
	}
	return declick(normalize(data, 0.5))
}

// screech is tyres losing their grip.
func screech() []float32 {
	n := newNoise(200)
	bp := bandpass(2400, 2)
	phase := 0.0
	return declick(normalize(render(0.7, func(t float64) float64 {
		phase += 2 * math.Pi * (1100 + 120*math.Sin(2*math.Pi*9*t)) / SampleRate
		squeal := 0.0
		for k := 1; k <= 6; k++ {
			squeal += math.Sin(float64(k)*phase) / float64(k)
		}
		return (squeal + 2*bp.tick(n.white())) * attack(t, 0.05) * decay(math.Max(0, t-0.3), 0.15)
	}), 0.5))
}

// squealLoop is tyres scrubbing the road for as long as they are wanted: a whistling tone that wanders in pitch, over
// the hiss of rubber on tarmac. The wobbles are whole numbers of cycles in its one second, so it repeats without a seam.
func squealLoop() []float32 {
	const base, swing = 1150.0, 90.0 // Hz.
	n := newNoise(220)
	bp := bandpass(3200, 1.2)
	for i := 0; i < 4000; i++ {
		bp.tick(n.white())
	}
	scrub := loopable(SampleRate, SampleRate/20, func() float64 { return bp.tick(n.white()) })
	i := 0
	data := render(1, func(t float64) float64 {
		// The pitch is base + swing*sin(2π·5t), whose phase is this: a whole number of cycles over the second.
		phi := 2*math.Pi*base*t - swing/5*math.Cos(2*math.Pi*5*t) + 0.4*math.Sin(2*math.Pi*3*t)
		tone := math.Sin(phi) + 0.5*math.Sin(2*phi+0.7) + 0.25*math.Sin(3*phi+1.9)
		grain := 1 + 0.3*math.Sin(2*math.Pi*23*t)
		v := tone*grain + 2.5*scrub[i]
		i++
		return soft(v, 1.4)
	})
	// The clipping of a lopsided wave leaves a little DC, which only costs headroom.
	var mean float64
	for _, v := range data {
		mean += float64(v)
	}
	mean /= float64(len(data))
	for i := range data {
		data[i] -= float32(mean)
	}
	return normalize(data, 0.6)
}

// wasted is the low, falling moan of a life ending.
func wasted() []float32 {
	n := newNoise(210)
	lp := newOnePole(120)
	phase := 0.0
	return declick(normalize(render(2.2, func(t float64) float64 {
		phase += 2 * math.Pi * (70 + 322*decay(t, 1.2)) * (1 + 0.01*math.Sin(2*math.Pi*5*t)) / SampleRate
		return (math.Sin(phase)+0.4*math.Sin(2*phase))*decay(t, 0.9)*attack(t, 0.02) + 3*lp.low(n.white())*decay(t, 0.7)
	}), 0.7))
}

// busted is handcuffs closing and a siren chirping once.
func busted() []float32 {
	data := make([]float32, int(1.1*SampleRate))
	mixInto(data, clickNoise(220, 3500, 3, 0.006, 0.05), 0, 1)
	mixInto(data, clickNoise(221, 3500, 3, 0.006, 0.05), 0.16, 0.8)
	phase := 0.0
	chirp := render(0.5, func(t float64) float64 {
		phase += 2 * math.Pi * (700 + 600*t) / SampleRate
		return soft(math.Sin(phase)+0.3*math.Sin(3*phase), 1.4) * decay(t, 0.25) * attack(t, 0.01)
	})
	mixInto(data, chirp, 0.3, 0.5)
	return declick(normalize(data, 0.7))
}
