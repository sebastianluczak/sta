package game

import (
	"bytes"
	"fmt"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/sfx"
)

const (
	// musicVolume is how loud the music plays, against the sound effects at full volume.
	musicVolume = 0.4
	// musicBlendSeconds is how much of the track's end is blended into its start where it loops. A lossy file does not
	// end exactly where its music does, and joining it cold makes a click.
	musicBlendSeconds = 0.1
	// bytesPerFrame is one stereo frame of 32-bit floats.
	bytesPerFrame = 8
)

// openMusic decodes the main theme as it plays, rather than all at once: it is nearly five minutes of sound, which is
// far too much to keep in memory as samples. The stream starts over by itself when it reaches the end.
func openMusic() (*audio.InfiniteLoop, error) {
	track, err := vorbis.DecodeF32(bytes.NewReader(sfx.MainTheme))
	if err != nil {
		return nil, fmt.Errorf("decode main theme: %w", err)
	}
	if track.SampleRate() != sfx.SampleRate {
		return nil, fmt.Errorf("main theme is %d Hz, the game plays at %d Hz", track.SampleRate(), sfx.SampleRate)
	}
	blend := int64(musicBlendSeconds*sfx.SampleRate) * bytesPerFrame
	return audio.NewInfiniteLoopF32(track, track.Length()-blend), nil
}

// startMusic begins playing the main theme, and returns nil, leaving the game silent of music, if it cannot.
func startMusic(ctx *audio.Context) *audio.Player {
	loop, err := openMusic()
	if err != nil {
		slog.Warn("no music", "error", err)
		return nil
	}
	player, err := ctx.NewPlayerF32(loop)
	if err != nil {
		slog.Warn("no music", "error", err)
		return nil
	}
	player.SetVolume(musicVolume)
	player.Play()
	return player
}
