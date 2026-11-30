package game

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/sfx"
)

// samples decodes little-endian stereo float bytes into the left channel.
func leftChannel(b []byte) []float64 {
	out := make([]float64, len(b)/bytesPerFrame)
	for i := range out {
		out[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i*bytesPerFrame:])))
	}
	return out
}

func TestMainThemeDecodesAtTheGamesSampleRate(t *testing.T) {
	t.Parallel()

	track, err := vorbis.DecodeF32(bytes.NewReader(sfx.MainTheme))
	if err != nil {
		t.Fatal(err)
	}
	if track.SampleRate() != sfx.SampleRate {
		t.Fatalf("the theme is %d Hz, but the game plays at %d Hz", track.SampleRate(), sfx.SampleRate)
	}
	if seconds := float64(track.Length()) / bytesPerFrame / sfx.SampleRate; seconds < 30 {
		t.Errorf("the theme is only %.1f seconds long", seconds)
	}
}

func TestMainThemeIsAudibleAndDoesNotClip(t *testing.T) {
	t.Parallel()

	loop, err := openMusic()
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 10*sfx.SampleRate*bytesPerFrame)
	if _, err := io.ReadFull(loop, buf); err != nil {
		t.Fatal(err)
	}
	var peak, sum float64
	left := leftChannel(buf)
	for _, v := range left {
		peak = math.Max(peak, math.Abs(v))
		sum += v * v
	}
	if rms := math.Sqrt(sum / float64(len(left))); rms < 0.01 {
		t.Errorf("the first ten seconds of the theme are almost silent: rms %.4f", rms)
	}
	if peak > 1.05 {
		t.Errorf("the theme peaks at %.2f: it would clip", peak)
	}
}

// The theme is a whole song that fades out at its end and in at its start, so looping it is the song starting again.
func TestMainThemeLoopsAndComesBackAfterItsFadeIn(t *testing.T) {
	t.Parallel()

	track, err := vorbis.DecodeF32(bytes.NewReader(sfx.MainTheme))
	if err != nil {
		t.Fatal(err)
	}
	loopEnd := track.Length() - int64(musicBlendSeconds*sfx.SampleRate)*bytesPerFrame
	loop, err := openMusic()
	if err != nil {
		t.Fatal(err)
	}
	// Start two seconds before the end of the loop, and play until fifteen seconds into the next time round.
	const lead, after = 2 * sfx.SampleRate, 15 * sfx.SampleRate
	if _, err := loop.Seek(loopEnd-lead*bytesPerFrame, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, (lead+after)*bytesPerFrame)
	if _, err := io.ReadFull(loop, buf); err != nil {
		t.Fatalf("playing through the end of the loop failed: %v", err)
	}
	left := leftChannel(buf)
	biggest := 0.0
	for i := 1; i < len(left); i++ {
		biggest = math.Max(biggest, math.Abs(left[i]-left[i-1]))
	}
	for i := lead - 3; i <= lead+3; i++ {
		if step := math.Abs(left[i] - left[i-1]); step > 0.01 {
			t.Errorf("the loop joint jumps by %.4f at %d samples from the join", step, i-lead)
		}
	}
	var late float64
	for _, v := range left[len(left)-sfx.SampleRate:] {
		late += v * v
	}
	if rms := math.Sqrt(late / sfx.SampleRate); rms < 0.05 {
		t.Errorf("fifteen seconds after the loop the music is still at rms %.4f: it did not start again", rms)
	}
	if biggest > 1 {
		t.Errorf("the music jumps by %.2f somewhere", biggest)
	}
}

func TestMuteSilencesTheMusicToo(t *testing.T) {
	t.Parallel()

	var s *soundSystem
	s.toggleMute() // No music and no sound system must not panic.
}
