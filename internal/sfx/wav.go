package sfx

import (
	"encoding/binary"
	"io"
	"math"
)

// WriteWAV writes a mono sound as a 16-bit WAV file, so it can be listened to outside the game.
func WriteWAV(w io.Writer, data []float32) error {
	size := uint32(len(data) * 2)
	header := []any{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + size, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(SampleRate), uint32(SampleRate * 2), uint16(2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, size,
	}
	for _, field := range header {
		if err := binary.Write(w, binary.LittleEndian, field); err != nil {
			return err
		}
	}
	pcm := make([]int16, len(data))
	for i, v := range data {
		pcm[i] = int16(math.Round(math.Max(-1, math.Min(1, float64(v))) * 32767))
	}
	return binary.Write(w, binary.LittleEndian, pcm)
}
