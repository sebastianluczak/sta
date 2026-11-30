package sfx

import (
	"math"
	"math/cmplx"
)

// fft is a plain radix-2 transform; the length must be a power of two.
func fft(x []complex128) []complex128 {
	n := len(x)
	if n == 1 {
		return []complex128{x[0]}
	}
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := 0; i < n/2; i++ {
		even[i], odd[i] = x[2*i], x[2*i+1]
	}
	e, o := fft(even), fft(odd)
	out := make([]complex128, n)
	for k := 0; k < n/2; k++ {
		t := cmplx.Rect(1, -2*math.Pi*float64(k)/float64(n)) * o[k]
		out[k], out[k+n/2] = e[k]+t, e[k]-t
	}
	return out
}

// magnitudes is the spectrum of a Hann-windowed 8192-sample stretch starting at from, up to half the sample rate.
func magnitudes(data []float32, from int) []float64 { return magnitudesN(data, from, 8192) }

// magnitudesN is magnitudes with a window of n samples: shorter for sharper timing, longer for sharper pitch.
func magnitudesN(data []float32, from, n int) []float64 {
	buf := make([]complex128, n)
	for i := 0; i < n; i++ {
		if j := from + i; j >= 0 && j < len(data) {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
			buf[i] = complex(float64(data[j])*w, 0)
		}
	}
	out := fft(buf)
	mags := make([]float64, n/2)
	for i := range mags {
		mags[i] = cmplx.Abs(out[i])
	}
	return mags
}

func binHz(bin int) float64 { return float64(bin) * SampleRate / 8192 }

// peakHz is the loudest frequency of the stretch starting at from.
func peakHz(data []float32, from int) float64 {
	mags := magnitudes(data, from)
	best := 1
	for i := 1; i < len(mags); i++ {
		if mags[i] > mags[best] {
			best = i
		}
	}
	return binHz(best)
}

func peak(data []float32) float64 {
	p := 0.0
	for _, v := range data {
		p = math.Max(p, math.Abs(float64(v)))
	}
	return p
}

func rms(data []float32) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(data)))
}

func mean(data []float32) float64 {
	sum := 0.0
	for _, v := range data {
		sum += float64(v)
	}
	return sum / float64(len(data))
}

// seam is how big the jump from a loop's last sample to its first is, compared with the biggest step inside it.
func seam(data []float32) float64 {
	biggest := 0.0
	for i := 1; i < len(data); i++ {
		biggest = math.Max(biggest, math.Abs(float64(data[i]-data[i-1])))
	}
	if biggest == 0 {
		return 0
	}
	return math.Abs(float64(data[0]-data[len(data)-1])) / biggest
}
