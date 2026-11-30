package sfx

import (
	"encoding/binary"
	"math"
	"sync"
)

const (
	// MaxVoices is how many sounds can play at once; past that, the least important one makes way.
	MaxVoices = 32
	// A voice that is fading out still occupies the mixer for a few milliseconds, so allow a few extra.
	fadingVoices = 16
	// Volume, pan, pitch and muffling glide to their new values over this long, so changes never click.
	glideSeconds = 0.012
	// bytesPerFrame is two channels of 32-bit floats.
	bytesPerFrame = 8
)

// Options say how a sound is to be played.
type Options struct {
	Gain     float64 // Volume, 0 to 1. Zero means silent.
	Pan      float64 // -1 is all left and 1 all right.
	Pitch    float64 // 1 is as recorded, 2 an octave up and twice as fast. Zero means 1.
	Muffle   float64 // 0 is clear and 1 sounds as if heard through a wall.
	Priority int     // Under pressure, lower priorities are cut first.
	Loop     bool    // Keep playing until stopped. Sounds recorded as loops always do.
}

// Voice is one sound being played. It can be steered while it plays, which is how an engine follows the car.
type Voice struct {
	mixer *Mixer
	snd   *Sound

	pos                          float64
	gain, pan, pitch, muffle     float64 // Where the voice is going.
	cGain, cPan, cPitch, cMuffle float64 // Where it is now.
	panL, panR, panFor           float64
	lowpassed                    float64

	priority int
	serial   uint64
	loop     bool
	fading   bool
	done     bool
}

// Mixer adds the playing voices together into one stereo stream. Reads come from the audio thread while the game
// starts and steers voices from its own, so everything is behind one lock.
type Mixer struct {
	mu     sync.Mutex
	voices []*Voice
	serial uint64
	master float64
	cMast  float64
}

// NewMixer makes a mixer with nothing playing, at full volume.
func NewMixer() *Mixer { return &Mixer{master: 1, cMast: 1} }

// SetMaster sets the overall volume, 0 to 1.
func (m *Mixer) SetMaster(volume float64) {
	m.mu.Lock()
	m.master = math.Max(0, math.Min(1, volume))
	m.mu.Unlock()
}

// Active is how many voices are sounding.
func (m *Mixer) Active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, v := range m.voices {
		if !v.fading {
			n++
		}
	}
	return n
}

func clampPan(p float64) float64 { return math.Max(-1, math.Min(1, p)) }

// Play starts a sound. When the mixer is full of more important sounds it returns a voice that does nothing.
func (m *Mixer) Play(s *Sound, o Options) *Voice {
	if o.Pitch == 0 {
		o.Pitch = 1
	}
	v := &Voice{
		mixer: m, snd: s, priority: o.Priority, loop: o.Loop || s.Loop,
		gain: o.Gain, pan: clampPan(o.Pan), pitch: o.Pitch, muffle: o.Muffle,
		cGain: o.Gain, cPan: clampPan(o.Pan), cPitch: o.Pitch, cMuffle: o.Muffle, panFor: math.NaN(),
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	v.serial = m.serial
	live := 0
	var victim *Voice
	for _, other := range m.voices {
		if other.fading {
			continue
		}
		live++
		if victim == nil || other.priority < victim.priority || other.priority == victim.priority && other.serial < victim.serial {
			victim = other
		}
	}
	if live >= MaxVoices && victim != nil {
		if victim.priority > v.priority {
			v.done = true
			return v
		}
		victim.fading, victim.gain = true, 0
	}
	if len(m.voices) >= MaxVoices+fadingVoices {
		v.done = true
		return v
	}
	m.voices = append(m.voices, v)
	return v
}

// Steer changes how a playing voice sounds. Changes glide in rather than jump.
func (v *Voice) Steer(gain, pan, pitch, muffle float64) {
	v.mixer.mu.Lock()
	defer v.mixer.mu.Unlock()
	if v.fading || v.done {
		return
	}
	v.gain, v.pan, v.pitch, v.muffle = math.Max(0, gain), clampPan(pan), math.Max(0.05, pitch), math.Max(0, math.Min(1, muffle))
}

// Stop fades the voice out and ends it.
func (v *Voice) Stop() {
	v.mixer.mu.Lock()
	v.fading, v.gain = true, 0
	v.mixer.mu.Unlock()
}

// Playing reports whether the voice is still sounding.
func (v *Voice) Playing() bool {
	v.mixer.mu.Lock()
	defer v.mixer.mu.Unlock()
	return !v.done && !v.fading
}

// glide is the share of the way to its target a value moves each sample.
var glide = 1 - math.Exp(-1/(glideSeconds*SampleRate))

// soften keeps the sum of many loud sounds from going over full scale: it leaves quiet sound alone and squeezes the
// rest smoothly into range.
func soften(x float64) float64 {
	const knee = 0.7
	a := math.Abs(x)
	if a <= knee {
		return x
	}
	return math.Copysign(knee+(1-knee)*math.Tanh((a-knee)/(1-knee)), x)
}

// next gives the voice's next sample, split between the channels.
func (v *Voice) next() (l, r float64) {
	v.cGain += (v.gain - v.cGain) * glide
	v.cPan += (v.pan - v.cPan) * glide
	v.cPitch += (v.pitch - v.cPitch) * glide
	v.cMuffle += (v.muffle - v.cMuffle) * glide
	if v.fading && v.cGain < 0.0005 {
		v.done = true
		return 0, 0
	}
	data := v.snd.Data
	i := int(v.pos)
	if i >= len(data) {
		v.done = true
		return 0, 0
	}
	frac := float32(v.pos - float64(i))
	j := i + 1
	if j >= len(data) {
		if v.loop {
			j = 0
		} else {
			j = i
		}
	}
	s := float64(data[i]*(1-frac) + data[j]*frac)
	if v.cMuffle > 0.001 || v.lowpassed != 0 {
		v.lowpassed += (s - v.lowpassed) * (1 - 0.92*v.cMuffle)
		s = v.lowpassed
	}
	if math.Abs(v.cPan-v.panFor) > 1e-4 || math.IsNaN(v.panFor) {
		angle := (v.cPan + 1) * math.Pi / 4
		v.panL, v.panR = math.Cos(angle), math.Sin(angle)
		v.panFor = v.cPan
	}
	s *= v.cGain
	v.pos += v.cPitch
	if v.pos >= float64(len(data)) {
		if v.loop {
			v.pos = math.Mod(v.pos, float64(len(data)))
		} else {
			v.done = true
		}
	}
	return s * v.panL, s * v.panR
}

// Read fills p with stereo 32-bit float samples, little-endian: the format the audio player wants. It never ends and
// never comes up short; with nothing playing it is silence.
func (m *Mixer) Read(p []byte) (int, error) {
	frames := len(p) / bytesPerFrame
	m.mu.Lock()
	defer m.mu.Unlock()
	for f := 0; f < frames; f++ {
		m.cMast += (m.master - m.cMast) * glide
		var l, r float64
		for _, v := range m.voices {
			if v.done {
				continue
			}
			vl, vr := v.next()
			l, r = l+vl, r+vr
		}
		l, r = soften(l*m.cMast), soften(r*m.cMast)
		binary.LittleEndian.PutUint32(p[f*bytesPerFrame:], math.Float32bits(float32(l)))
		binary.LittleEndian.PutUint32(p[f*bytesPerFrame+4:], math.Float32bits(float32(r)))
	}
	live := m.voices[:0]
	for _, v := range m.voices {
		if !v.done {
			live = append(live, v)
		}
	}
	clear(m.voices[len(live):])
	m.voices = live
	return frames * bytesPerFrame, nil
}
