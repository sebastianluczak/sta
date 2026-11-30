package sfx

import (
	"encoding/binary"
	"math"
	"sync"
	"testing"
)

// pull reads frames from the mixer and returns the left and right channels.
func pull(m *Mixer, frames int) (l, r []float64) {
	buf := make([]byte, frames*bytesPerFrame)
	n, err := m.Read(buf)
	if err != nil || n != len(buf) {
		panic("the mixer must always fill the buffer")
	}
	for i := 0; i < frames; i++ {
		l = append(l, float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8:]))))
		r = append(r, float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8+4:]))))
	}
	return l, r
}

func constant(n int, v float32) *Sound {
	data := make([]float32, n)
	for i := range data {
		data[i] = v
	}
	return &Sound{Name: "constant", Data: data}
}

func TestMixerSilentWithNothingPlaying(t *testing.T) {
	l, r := pull(NewMixer(), 500)
	for i := range l {
		if l[i] != 0 || r[i] != 0 {
			t.Fatal("silence expected")
		}
	}
}

func TestMixerPlaysAOneShotOnceAndForgetsIt(t *testing.T) {
	m := NewMixer()
	v := m.Play(constant(100, 0.5), Options{Gain: 1})
	l, _ := pull(m, 300)
	if want := 0.5 * math.Cos(math.Pi/4); math.Abs(l[50]-want) > 1e-6 {
		t.Errorf("centre-panned sample = %.4f, want %.4f", l[50], want)
	}
	if l[99] == 0 || l[100] != 0 {
		t.Errorf("sound should last exactly 100 samples: [99]=%v [100]=%v", l[99], l[100])
	}
	if m.Active() != 0 || v.Playing() {
		t.Error("a finished sound should be gone")
	}
}

func TestMixerPanKeepsPowerAndSendsSoundTheRightWay(t *testing.T) {
	for _, pan := range []float64{-1, -0.5, 0, 0.5, 1} {
		m := NewMixer()
		m.Play(constant(10, 0.4), Options{Gain: 1, Pan: pan})
		l, r := pull(m, 5)
		if power := l[2]*l[2] + r[2]*r[2]; math.Abs(power-0.16) > 1e-6 {
			t.Errorf("pan %.1f: power = %.4f, want 0.16", pan, power)
		}
		if pan < 0 && l[2] <= r[2] || pan > 0 && r[2] <= l[2] {
			t.Errorf("pan %.1f is on the wrong side: %.3f %.3f", pan, l[2], r[2])
		}
	}
	m := NewMixer()
	m.Play(constant(10, 0.4), Options{Gain: 1, Pan: -1})
	if _, r := pull(m, 5); math.Abs(r[2]) > 1e-9 {
		t.Error("hard left should be silent on the right")
	}
}

func TestMixerPitchPlaysFasterAndHigher(t *testing.T) {
	m := NewMixer()
	m.Play(constant(1000, 0.3), Options{Gain: 1, Pitch: 2})
	l, _ := pull(m, 1000)
	lasted := 0
	for _, x := range l {
		if x != 0 {
			lasted++
		}
	}
	if lasted < 495 || lasted > 505 {
		t.Errorf("an octave up should take half as long: %d samples", lasted)
	}
}

func TestMixerLoopsUntilStopped(t *testing.T) {
	m := NewMixer()
	v := m.Play(constant(100, 0.3), Options{Gain: 1, Loop: true})
	for i := 0; i < 20; i++ {
		l, _ := pull(m, 1000)
		if l[999] == 0 {
			t.Fatalf("looping sound went quiet after %d samples", (i+1)*1000)
		}
	}
	v.Stop()
	pull(m, 2000)
	if m.Active() != 0 || v.Playing() {
		t.Error("stopped voice should be gone after a moment")
	}
}

func TestMixerStopFadesInsteadOfClicking(t *testing.T) {
	m := NewMixer()
	v := m.Play(constant(100000, 0.5), Options{Gain: 1})
	pull(m, 100)
	v.Stop()
	l, _ := pull(m, 6000)
	biggest := 0.0
	for i := 1; i < len(l); i++ {
		biggest = math.Max(biggest, math.Abs(l[i]-l[i-1]))
	}
	if biggest > 0.01 {
		t.Errorf("stopping jumped by %.4f in one sample: that is a click", biggest)
	}
	if l[len(l)-1] != 0 {
		t.Error("the voice should end silent")
	}
}

func TestMixerSteerGlidesWithoutZipperNoise(t *testing.T) {
	m := NewMixer()
	v := m.Play(constant(100000, 0.5), Options{Gain: 0.2, Loop: true})
	pull(m, 200)
	v.Steer(1, 1, 1, 0)
	l, r := pull(m, 4000)
	biggest := 0.0
	for i := 1; i < len(l); i++ {
		biggest = math.Max(biggest, math.Max(math.Abs(l[i]-l[i-1]), math.Abs(r[i]-r[i-1])))
	}
	if biggest > 0.005 {
		t.Errorf("a change in volume and pan jumped %.4f in one sample", biggest)
	}
	if want := 0.5; math.Abs(r[len(r)-1]-want) > 0.01 || math.Abs(l[len(l)-1]) > 0.01 {
		t.Errorf("should settle hard right at full volume: %.3f %.3f", l[len(l)-1], r[len(r)-1])
	}
}

func TestMixerMuffleTakesTheHighsOut(t *testing.T) {
	tone := render(1, func(t float64) float64 { return math.Sin(2 * math.Pi * 6000 * t) })
	energy := func(muffle float64) float64 {
		m := NewMixer()
		m.Play(&Sound{Data: tone}, Options{Gain: 1, Muffle: muffle})
		l, _ := pull(m, 20000)
		sum := 0.0
		for _, x := range l[2000:] {
			sum += x * x
		}
		return sum
	}
	clear, half, walled := energy(0), energy(0.5), energy(1)
	if walled > clear*0.03 {
		t.Errorf("full muffling left %.1f%% of a 6 kHz tone", 100*walled/clear)
	}
	if !(walled < half && half < clear) {
		t.Errorf("muffling should be gradual: %.3f %.3f %.3f", clear, half, walled)
	}
}

func TestMixerMasterVolumeMutes(t *testing.T) {
	m := NewMixer()
	m.Play(constant(100000, 0.5), Options{Gain: 1})
	m.SetMaster(0)
	pull(m, 12000)
	l, r := pull(m, 100)
	for i := range l {
		if math.Abs(l[i]) > 1e-4 || math.Abs(r[i]) > 1e-4 {
			t.Fatal("master volume 0 should silence everything")
		}
	}
	m.SetMaster(1)
	if l, _ := pull(m, 12000); math.Abs(l[11999]) < 0.3 {
		t.Error("restoring the master volume should bring the sound back")
	}
}

func TestMixerNeverExceedsFullScale(t *testing.T) {
	m := NewMixer()
	for i := 0; i < MaxVoices; i++ {
		m.Play(constant(5000, 1), Options{Gain: 1, Pan: -1 + 2*float64(i%2)})
	}
	l, r := pull(m, 4000)
	for i := range l {
		if math.Abs(l[i]) > 1 || math.Abs(r[i]) > 1 {
			t.Fatalf("sample %d is %.3f, %.3f: over full scale", i, l[i], r[i])
		}
	}
}

func TestMixerFullMakesWayForTheImportantAndDropsTheTrivial(t *testing.T) {
	m := NewMixer()
	var low []*Voice
	for i := 0; i < MaxVoices; i++ {
		low = append(low, m.Play(constant(100000, 0.01), Options{Gain: 1, Priority: 1}))
	}
	loud := m.Play(constant(100000, 0.01), Options{Gain: 1, Priority: 9})
	pull(m, 2000)
	if !loud.Playing() {
		t.Error("an important sound should get a voice")
	}
	if low[0].Playing() {
		t.Error("the oldest low-priority voice should have been cut")
	}
	if !low[1].Playing() {
		t.Error("only one voice should be cut")
	}
	if m.Active() != MaxVoices {
		t.Errorf("%d voices playing, want %d", m.Active(), MaxVoices)
	}
	dropped := m.Play(constant(100, 0.5), Options{Gain: 1, Priority: 0})
	if dropped.Playing() || m.Active() != MaxVoices {
		t.Error("a trivial sound should not displace anything when the mixer is full of better ones")
	}
}

func TestMixerSteeringADeadVoiceIsHarmless(t *testing.T) {
	m := NewMixer()
	v := m.Play(constant(10, 0.5), Options{Gain: 1})
	pull(m, 100)
	v.Steer(1, 0, 1, 0)
	v.Stop()
	if m.Active() != 0 {
		t.Error("nothing should be playing")
	}
}

func TestMixerReadsAndPlaysFromDifferentThreads(t *testing.T) {
	m := NewMixer()
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 4096)
		for {
			select {
			case <-done:
				return
			default:
				_, _ = m.Read(buf)
			}
		}
	}()
	for i := 0; i < 500; i++ {
		v := m.Play(constant(2000, 0.2), Options{Gain: 1, Loop: i%3 == 0})
		v.Steer(0.5, 0.3, 1.2, 0.1)
		if i%2 == 0 {
			v.Stop()
		}
		m.SetMaster(1)
	}
	close(done)
	wg.Wait()
}

func TestMixerAFullBufferWithPartialFrameStillWorks(t *testing.T) {
	m := NewMixer()
	n, err := m.Read(make([]byte, 21))
	if err != nil || n != 16 {
		t.Errorf("Read of 21 bytes = %d, %v: want two whole frames", n, err)
	}
}
