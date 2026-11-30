// Package sfx makes the game's sound effects from nothing but arithmetic, and mixes them for playback. It knows nothing
// of the game or the graphics engine: sounds are plain slices of samples, so they can be measured, tested and written to
// files to be listened to.
package sfx

import "math"

// SampleRate is how many samples make a second of sound.
const SampleRate = 44100

// noise is a small deterministic source of random numbers, so that every build of a sound is the same sound.
type noise struct{ state uint64 }

func newNoise(seed uint64) *noise { return &noise{state: seed*0x9e3779b97f4a7c15 + 0x2545f4914f6cdd1d} }

func (n *noise) u64() uint64 {
	n.state ^= n.state >> 12
	n.state ^= n.state << 25
	n.state ^= n.state >> 27
	return n.state * 0x2545f4914f6cdd1d
}

// white is a random number from -1 up to 1.
func (n *noise) white() float64 { return float64(int64(n.u64())>>11) / float64(1<<52) }

// unit is a random number from 0 up to 1.
func (n *noise) unit() float64 { return float64(n.u64()>>11) / float64(1<<53) }

// onePole is the gentlest filter there is: a lowpass that smooths the signal, or, by subtraction, a highpass.
type onePole struct{ a, y float64 }

func newOnePole(cutoff float64) onePole {
	return onePole{a: 1 - math.Exp(-2*math.Pi*cutoff/SampleRate)}
}

// retune changes the cutoff while the filter runs.
func (f *onePole) retune(cutoff float64) { f.a = 1 - math.Exp(-2*math.Pi*cutoff/SampleRate) }

func (f *onePole) low(x float64) float64 {
	f.y += f.a * (x - f.y)
	return f.y
}

func (f *onePole) high(x float64) float64 { return x - f.low(x) }

// biquad is a resonant filter section, used as a bandpass to give noise a pitch.
type biquad struct{ b0, b1, b2, a1, a2, x1, x2, y1, y2 float64 }

// bandpass is a filter that lets through a narrow band around a frequency; q is how narrow.
func bandpass(freq, q float64) biquad {
	w := 2 * math.Pi * freq / SampleRate
	alpha := math.Sin(w) / (2 * q)
	a0 := 1 + alpha
	return biquad{b0: alpha / a0, b2: -alpha / a0, a1: -2 * math.Cos(w) / a0, a2: (1 - alpha) / a0}
}

func (b *biquad) tick(x float64) float64 {
	y := b.b0*x + b.b1*b.x1 + b.b2*b.x2 - b.a1*b.y1 - b.a2*b.y2
	b.x2, b.x1, b.y2, b.y1 = b.x1, x, b.y1, y
	return y
}

// decay is an exponential fade: 1 at the start and 1/e after tau seconds.
func decay(t, tau float64) float64 { return math.Exp(-t / tau) }

// attack ramps a sound up over the first few milliseconds, so it does not start with a click.
func attack(t, seconds float64) float64 { return math.Min(1, t/seconds) }

// render builds a mono sound of the given length by asking for each sample in turn.
func render(seconds float64, sample func(t float64) float64) []float32 {
	data := make([]float32, int(math.Round(seconds*SampleRate)))
	for i := range data {
		data[i] = float32(sample(float64(i) / SampleRate))
	}
	return data
}

// soft squashes loud peaks smoothly instead of clipping them, which sounds like warmth rather than damage.
func soft(x, drive float64) float64 { return math.Tanh(drive*x) / math.Tanh(drive) }

// normalize scales a sound so its loudest sample is peak.
func normalize(data []float32, peak float64) []float32 {
	loudest := 0.0
	for _, v := range data {
		loudest = math.Max(loudest, math.Abs(float64(v)))
	}
	if loudest == 0 {
		return data
	}
	k := float32(peak / loudest)
	for i := range data {
		data[i] *= k
	}
	return data
}

// declick fades the very start and end of a one-shot sound to silence, over a millisecond or so, so it cannot click.
func declick(data []float32) []float32 {
	in, out := int(math.Round(0.001*SampleRate)), int(math.Round(0.004*SampleRate))
	for i := 0; i < in && i < len(data); i++ {
		data[i] *= float32(i) / float32(in)
	}
	for i := 0; i < out && i < len(data); i++ {
		data[len(data)-1-i] *= float32(i) / float32(out)
	}
	return data
}

// mixInto adds a sound into another at an offset in seconds, scaled by gain.
func mixInto(dst, src []float32, at, gain float64) {
	start := int(math.Round(at * SampleRate))
	for i, v := range src {
		if j := start + i; j >= 0 && j < len(dst) {
			dst[j] += v * float32(gain)
		}
	}
}

// bellPartials are a struck bell's overtones: how high each is above the note, how strong, and how much faster than the
// note it dies away.
var bellPartials = func() (partials [4]struct{ ratio, amp, quick float64 }) {
	for i, p := range [...]struct{ ratio, amp float64 }{{1, 1}, {2.76, 0.5}, {5.4, 0.24}, {8.93, 0.1}} {
		partials[i].ratio, partials[i].amp, partials[i].quick = p.ratio, p.amp, math.Pow(p.ratio, 0.55)
	}
	return partials
}()

// bellTone is a struck bell's sound at time t after the strike: a pure tone and the inharmonic overtones that make it
// ring like metal rather than hum like a flute.
func bellTone(t, freq, tau float64) float64 {
	if t < 0 {
		return 0
	}
	sum := 0.0
	for _, p := range bellPartials {
		sum += p.amp * math.Sin(2*math.Pi*freq*p.ratio*t) * decay(t, tau/p.quick)
	}
	return sum * attack(t, 0.0008)
}
