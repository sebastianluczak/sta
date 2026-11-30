package sfx

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"testing"
)

var bank = NewBank()

func TestBankEverySoundExistsAndIsSane(t *testing.T) {
	seen := map[string]bool{}
	for id := ID(0); id < Count; id++ {
		if id.String() == "unknown" || names[id] == "" {
			t.Fatalf("sound %d has no name", id)
		}
		if bank.Variants(id) == 0 {
			t.Fatalf("%v has no recording", id)
		}
		for v := 0; v < bank.Variants(id); v++ {
			s := bank.Sound(id, v)
			if seen[s.Name] {
				t.Errorf("two sounds are called %q", s.Name)
			}
			seen[s.Name] = true
			for i, x := range s.Data {
				if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
					t.Fatalf("%s sample %d is %v", s.Name, i, x)
				}
			}
			if p := peak(s.Data); p < 0.3 || p > 1 {
				t.Errorf("%s peaks at %.2f: wanted between 0.3 and 1", s.Name, p)
			}
			if dc := math.Abs(mean(s.Data)); dc > 0.01 {
				t.Errorf("%s has a DC offset of %.4f, which wastes headroom", s.Name, dc)
			}
		}
	}
}

func TestBankOneShotsStartAndEndInSilence(t *testing.T) {
	for id := ID(0); id < Count; id++ {
		for v := 0; v < bank.Variants(id); v++ {
			s := bank.Sound(id, v)
			if s.Loop {
				continue
			}
			if first, last := math.Abs(float64(s.Data[0])), math.Abs(float64(s.Data[len(s.Data)-1])); first > 0.01 || last > 0.01 {
				t.Errorf("%s would click: it starts at %.3f and ends at %.3f", s.Name, first, last)
			}
		}
	}
}

func TestBankLoopsAreSeamless(t *testing.T) {
	for _, id := range []ID{EngineLoop, SirenLoop, PhoneRing, SquealLoop} {
		s := bank.Sound(id, 0)
		if !s.Loop {
			t.Errorf("%v should loop", id)
		}
		if got := seam(s.Data); got > 1 {
			t.Errorf("%v jumps %.2f times its biggest step where it wraps", id, got)
		}
	}
}

func TestBankLengths(t *testing.T) {
	ranges := map[ID][2]float64{
		Pistol: {0.2, 0.8}, SMG: {0.1, 0.4}, Shotgun: {0.5, 1.2}, Explosion: {1.5, 3}, CrashHeavy: {0.8, 1.6},
		FootPavement: {0.05, 0.25}, FootWood: {0.05, 0.25}, FootCarpet: {0.05, 0.25}, FootSand: {0.05, 0.3},
		UIMove: {0.03, 0.2}, DryClick: {0.03, 0.15}, EngineLoop: {1, 1}, SirenLoop: {2, 2}, PhoneRing: {3, 3}, SquealLoop: {1, 1},
		Wasted: {1.5, 3}, Coin: {0.4, 1},
	}
	for id, want := range ranges {
		for v := 0; v < bank.Variants(id); v++ {
			if got := bank.Sound(id, v).Seconds(); got < want[0] || got > want[1] {
				t.Errorf("%v is %.2fs long, wanted %.2f to %.2f", id, got, want[0], want[1])
			}
		}
	}
}

func TestBankImpactsFadeAway(t *testing.T) {
	for _, id := range []ID{Pistol, SMG, Shotgun, Explosion, CrashHeavy, CarHit, DoorOpen, Thump} {
		d := bank.Sound(id, 0).Data
		head, tail := rms(d[:len(d)*3/10]), rms(d[len(d)*7/10:])
		if tail > head*0.2 {
			t.Errorf("%v is still at %.0f%% of its opening loudness at the end", id, 100*tail/head)
		}
	}
}

func TestBankExplosionRumblesAfterItsBang(t *testing.T) {
	d := bank.Sound(Explosion, 0).Data
	at := int(0.7 * SampleRate)
	mags := magnitudesN(d, at, 4096)
	var low, high float64
	for i, m := range mags {
		switch f := float64(i) * SampleRate / 4096; {
		case f < 200:
			low += m * m
		case f > 3000:
			high += m * m
		}
	}
	if db := 10 * math.Log10(low/high); db < 15 {
		t.Errorf("the explosion's tail is only %.0f dB heavier in the bass than the treble; it should rumble", db)
	}
}

func TestBankEngineIsMadeOfWholeHarmonicsOfItsFiringRate(t *testing.T) {
	d := bank.Sound(EngineLoop, 0).Data
	f := peakHz(d, 0)
	if off := math.Abs(f/36 - math.Round(f/36)); off > 0.2 {
		t.Errorf("the engine's loudest tone is %.0f Hz, not a multiple of its 36 Hz firing rate", f)
	}
	if f > 800 {
		t.Errorf("the engine's loudest tone is %.0f Hz: too whiny for a rumble", f)
	}
}

func TestBankSirenWailsWithinTheSirenBand(t *testing.T) {
	d := bank.Sound(SirenLoop, 0).Data
	lowest, highest := math.Inf(1), 0.0
	for _, at := range []float64{0.05, 0.5, 1.0, 1.5} {
		f := peakHz(d, int(at*SampleRate))
		lowest, highest = math.Min(lowest, f), math.Max(highest, f)
	}
	if lowest < 500 || highest > 1500 {
		t.Errorf("the siren sweeps %.0f to %.0f Hz: outside the 500 to 1500 band", lowest, highest)
	}
	if highest-lowest < 150 {
		t.Errorf("the siren only moves %.0f Hz: it should wail", highest-lowest)
	}
}

func TestBankPhoneRingsTwiceThenPauses(t *testing.T) {
	d := bank.Sound(PhoneRing, 0).Data
	at := func(s float64) int { return int(s * SampleRate) }
	if rms(d[at(0.05):at(0.35)]) < 0.05 || rms(d[at(0.65):at(0.95)]) < 0.05 {
		t.Error("the phone should ring in two bursts")
	}
	if rms(d[at(0.42):at(0.58)]) > 0.001 || rms(d[at(1.1):at(2.95)]) > 0.001 {
		t.Error("the phone should be quiet between bursts and for the rest of the three seconds")
	}
}

func TestBankCoinsAreHigh(t *testing.T) {
	if f := peakHz(bank.Sound(Coin, 0).Data, 0); f < 1400 {
		t.Errorf("the coin's loudest tone is %.0f Hz; a coin should ring high", f)
	}
}

func TestBankVariantsDiffer(t *testing.T) {
	for _, id := range []ID{FootPavement, FootWood, FootCarpet, FootSand, Ricochet, Crackle} {
		if bank.Variants(id) < 2 {
			t.Errorf("%v should come in variants so repeats do not sound mechanical", id)
			continue
		}
		if slices.Equal(bank.Sound(id, 0).Data, bank.Sound(id, 1).Data) {
			t.Errorf("%v's variants are identical", id)
		}
	}
}

func TestBankSoundPicksAnyVariantNumber(t *testing.T) {
	n := bank.Variants(FootWood)
	if bank.Sound(FootWood, n) != bank.Sound(FootWood, 0) || bank.Sound(FootWood, -1) != bank.Sound(FootWood, 1) {
		t.Error("variant numbers should wrap round")
	}
}

func TestBankIsTheSameEveryTime(t *testing.T) {
	again := NewBank()
	for id := ID(0); id < Count; id++ {
		if !slices.Equal(bank.Sound(id, 0).Data, again.Sound(id, 0).Data) {
			t.Errorf("%v came out differently the second time", id)
		}
	}
}

func TestWriteWAV(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteWAV(&buf, []float32{0, 1, -1, 2}); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if string(b[:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " || string(b[36:40]) != "data" {
		t.Fatalf("not a WAV header: %q", b[:44])
	}
	if got := binary.LittleEndian.Uint32(b[40:]); got != 8 {
		t.Errorf("data size = %d, want 8", got)
	}
	pcm := []int16{int16(binary.LittleEndian.Uint16(b[44:])), int16(binary.LittleEndian.Uint16(b[46:])), int16(binary.LittleEndian.Uint16(b[48:])), int16(binary.LittleEndian.Uint16(b[50:]))}
	if want := []int16{0, 32767, -32767, 32767}; !slices.Equal(pcm, want) {
		t.Errorf("pcm = %v, want %v (loud samples clamp)", pcm, want)
	}
	if len(b) != 52 {
		t.Errorf("file is %d bytes, want 52", len(b))
	}
}

func TestBankSquealIsAWhistleOverHiss(t *testing.T) {
	d := bank.Sound(SquealLoop, 0).Data
	for _, at := range []float64{0.05, 0.3, 0.6, 0.9} {
		if f := peakHz(d, int(at*SampleRate)); f < 900 || f > 1500 {
			t.Errorf("the squeal's loudest tone at %.2fs is %.0f Hz: outside the 900 to 1500 Hz whistle band", at, f)
		}
	}
	var whistle, hiss float64
	for i, m := range magnitudes(d, 0) {
		switch f := binHz(i); {
		case f > 900 && f < 3600:
			whistle += m * m
		case f > 4000 && f < 9000:
			hiss += m * m
		}
	}
	if whistle <= hiss || hiss == 0 {
		t.Errorf("the squeal has %.1f dB of whistle over its hiss, want the whistle louder but the hiss present", 10*math.Log10(whistle/hiss))
	}
}
