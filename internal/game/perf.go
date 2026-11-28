package game

import (
	"fmt"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	perfHistory   = 120 // Frames of timing kept for the graph: two seconds at 60 FPS.
	perfSmoothing = 0.1
	perfSlowEvery = 500 * time.Millisecond // Memory and graphics stats cost a little to read, so they are read twice a second.
)

// frameSample is one frame's timings in milliseconds: how long since the frame before it, and how much of that the
// game's own thread spent running Update and Draw.
type frameSample struct{ interval, busy float64 }

// perfStats collects frame timings and, while shown, the slower memory and graphics readings.
type perfStats struct {
	enabled bool

	updateMs, simMs, drawMs float64 // Smoothed: the figures on screen would otherwise be a blur.
	simLast                 time.Duration
	pendingBusy             float64 // Update time since the last Draw: there can be several Updates to a frame, or none.
	lastDraw                time.Time

	history [perfHistory]frameSample
	count   int
	next    int

	slowAt time.Time
	mem    runtime.MemStats
	gpu    ebiten.DebugInfo
}

func smooth(previous, value float64) float64 {
	if previous == 0 {
		return value
	}
	return previous + (value-previous)*perfSmoothing
}

func milliseconds(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// recordUpdate notes how long one Update took, and how much of that was the simulation step.
func (p *perfStats) recordUpdate(total time.Duration) {
	p.pendingBusy += milliseconds(total)
	p.updateMs = smooth(p.updateMs, milliseconds(total))
	p.simMs = smooth(p.simMs, milliseconds(p.simLast))
	p.simLast = 0
}

// recordDraw notes how long a Draw took and closes the frame: its interval is the time since the previous Draw began.
func (p *perfStats) recordDraw(started time.Time, took time.Duration) {
	p.drawMs = smooth(p.drawMs, milliseconds(took))
	if !p.lastDraw.IsZero() {
		p.push(frameSample{interval: milliseconds(started.Sub(p.lastDraw)), busy: p.pendingBusy + milliseconds(took)})
	}
	p.lastDraw = started
	p.pendingBusy = 0
}

func (p *perfStats) push(s frameSample) {
	p.history[p.next] = s
	p.next = (p.next + 1) % perfHistory
	p.count = min(p.count+1, perfHistory)
}

// samples returns the kept frames, oldest first.
func (p *perfStats) samples() []frameSample {
	out := make([]frameSample, 0, p.count)
	start := (p.next - p.count + perfHistory) % perfHistory
	for i := range p.count {
		out = append(out, p.history[(start+i)%perfHistory])
	}
	return out
}

// averages are the mean frame interval and the mean time the thread was busy, over the last n frames.
func averages(samples []frameSample, n int) (interval, busy float64) {
	samples = samples[max(0, len(samples)-n):]
	if len(samples) == 0 {
		return 0, 0
	}
	for _, s := range samples {
		interval += s.interval
		busy += s.busy
	}
	return interval / float64(len(samples)), busy / float64(len(samples))
}

// worst is the longest frame interval among the samples.
func worst(samples []frameSample) float64 {
	longest := 0.0
	for _, s := range samples {
		longest = max(longest, s.interval)
	}
	return longest
}

// busyShare is the part of the frame, as a percentage, the game's thread spent working rather than waiting.
func busyShare(interval, busy float64) float64 {
	if interval <= 0 {
		return 0
	}
	return min(100, 100*busy/interval)
}

// refreshSlow reads the memory and graphics figures, at most twice a second.
func (p *perfStats) refreshSlow(now time.Time) {
	if now.Sub(p.slowAt) < perfSlowEvery {
		return
	}
	p.slowAt = now
	runtime.ReadMemStats(&p.mem)
	ebiten.ReadDebugInfo(&p.gpu)
}

// debugSnapshot is every figure the overlay shows, gathered so the text can be built and tested without a window.
type debugSnapshot struct {
	FPS, TPS                          float64
	FrameMs, WorstMs                  float64
	UpdateMs, SimMs, DrawMs           float64
	BusyPercent, IdleMs               float64
	Library                           string
	VRAMMB, HeapMB                    float64
	GCCount                           uint32
	GCPauseMs                         float64
	VSync                             bool
	RenderW, RenderH, Scale           int
	Zoom                              float64
	Peds, Cars, Parked                int
	Roofs, Vehicles, Trees, Particles int
}

// lines lays the figures out as the overlay's rows of text, each short enough for a narrow card.
func (d debugSnapshot) lines() []string {
	vsync := "OFF"
	if d.VSync {
		vsync = "ON"
	}
	return []string{
		fmt.Sprintf("FPS %5.1f   TPS %4.1f", d.FPS, d.TPS),
		fmt.Sprintf("FRAME %5.2f MS  WORST %5.1f", d.FrameMs, d.WorstMs),
		fmt.Sprintf("UPDATE %4.2f MS  SIM %4.2f", d.UpdateMs, d.SimMs),
		fmt.Sprintf("DRAW %5.2f MS", d.DrawMs),
		fmt.Sprintf("BUSY %3.0f%%  IDLE %4.1f MS", d.BusyPercent, d.IdleMs),
		fmt.Sprintf("GPU %s  %.0f MB", d.Library, d.VRAMMB),
		fmt.Sprintf("VSYNC %s  %dX%d  X%d", vsync, d.RenderW, d.RenderH, d.Scale),
		fmt.Sprintf("HEAP %.0f MB  GC %d  %.2f MS", d.HeapMB, d.GCCount, d.GCPauseMs),
		fmt.Sprintf("PEDS %d  CARS %d  PARKED %d", d.Peds, d.Cars, d.Parked),
		fmt.Sprintf("DRAWN ROOF %d  CAR %d", d.Roofs, d.Vehicles),
		fmt.Sprintf("      TREE %d  FX %d", d.Trees, d.Particles),
	}
}

// lastGCPauseMs is how long the most recent garbage collection paused the program.
func lastGCPauseMs(m *runtime.MemStats) float64 {
	if m.NumGC == 0 {
		return 0
	}
	return float64(m.PauseNs[(m.NumGC+255)%256]) / 1e6
}
