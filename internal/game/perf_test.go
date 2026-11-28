package game

import (
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFrameTimingsPairUpdateAndDraw(t *testing.T) {
	t.Parallel()

	var p perfStats
	start := time.Now()

	p.simLast = 1 * time.Millisecond
	p.recordUpdate(2 * time.Millisecond)
	p.recordDraw(start, 3*time.Millisecond)
	if p.count != 0 {
		t.Fatal("the first frame has no predecessor, so it has no interval to record")
	}

	// A frame that ran two updates catches up their time into its busy figure.
	p.recordUpdate(1 * time.Millisecond)
	p.recordUpdate(1 * time.Millisecond)
	p.recordDraw(start.Add(16*time.Millisecond), 4*time.Millisecond)
	samples := p.samples()
	if len(samples) != 1 {
		t.Fatalf("%d samples, want 1", len(samples))
	}
	if math.Abs(samples[0].interval-16) > 1e-6 || math.Abs(samples[0].busy-6) > 1e-6 {
		t.Errorf("sample %+v, want a 16 ms frame with 2 ms of updates and 4 ms of drawing", samples[0])
	}
	if p.pendingBusy != 0 {
		t.Error("update time leaked into the next frame")
	}
	if p.updateMs <= 0 || p.simMs <= 0 || p.drawMs <= 0 {
		t.Errorf("smoothed figures not recorded: update %v sim %v draw %v", p.updateMs, p.simMs, p.drawMs)
	}
}

func TestSmoothingStartsAtTheFirstValueAndChasesSlowly(t *testing.T) {
	t.Parallel()

	if smooth(0, 7) != 7 {
		t.Error("the first reading should be taken as it is")
	}
	if got := smooth(10, 20); math.Abs(got-11) > 1e-9 {
		t.Errorf("smooth(10, 20) = %v, want a tenth of the way: 11", got)
	}
}

func TestHistoryKeepsTheLatestFramesInOrder(t *testing.T) {
	t.Parallel()

	var p perfStats
	for i := range perfHistory + 10 {
		p.push(frameSample{interval: float64(i)})
	}
	samples := p.samples()
	if len(samples) != perfHistory {
		t.Fatalf("%d samples kept, want %d", len(samples), perfHistory)
	}
	if samples[0].interval != 10 || samples[len(samples)-1].interval != perfHistory+9 {
		t.Errorf("history runs from %v to %v, want 10 to %d, oldest first", samples[0].interval, samples[len(samples)-1].interval, perfHistory+9)
	}
	for i := 1; i < len(samples); i++ {
		if samples[i].interval != samples[i-1].interval+1 {
			t.Fatalf("history out of order at %d", i)
		}
	}
}

func TestAveragesWorstAndBusyShare(t *testing.T) {
	t.Parallel()

	samples := []frameSample{{10, 2}, {20, 4}, {30, 6}, {40, 8}}
	if interval, busy := averages(samples, 2); interval != 35 || busy != 7 {
		t.Errorf("last two average to %v and %v, want 35 and 7", interval, busy)
	}
	if interval, busy := averages(samples, 100); interval != 25 || busy != 5 {
		t.Errorf("all four average to %v and %v, want 25 and 5", interval, busy)
	}
	if interval, busy := averages(nil, 5); interval != 0 || busy != 0 {
		t.Error("no frames should average to nothing")
	}
	if worst(samples) != 40 || worst(nil) != 0 {
		t.Error("worst frame wrong")
	}
	if got := busyShare(20, 5); got != 25 {
		t.Errorf("busyShare(20, 5) = %v, want 25", got)
	}
	if busyShare(0, 5) != 0 || busyShare(10, 50) != 100 {
		t.Error("busy share must cope with no interval and cap at 100%")
	}
}

func TestLastGCPause(t *testing.T) {
	t.Parallel()

	var m runtime.MemStats
	if lastGCPauseMs(&m) != 0 {
		t.Error("no collections yet should read 0")
	}
	m.NumGC = 3
	m.PauseNs[(3+255)%256] = 2_000_000
	if got := lastGCPauseMs(&m); math.Abs(got-2) > 1e-9 {
		t.Errorf("lastGCPauseMs = %v, want 2", got)
	}
}

func TestDebugLinesAreShortAndComplete(t *testing.T) {
	t.Parallel()

	snap := debugSnapshot{
		FPS: 143.9, TPS: 60, FrameMs: 6.95, WorstMs: 123.4,
		UpdateMs: 0.42, SimMs: 0.31, DrawMs: 2.1,
		BusyPercent: 38, IdleMs: 4.4,
		Library: "OpenGL", VRAMMB: 212.4, HeapMB: 42, GCCount: 17, GCPauseMs: 0.3,
		VSync: true, RenderW: 1536, RenderH: 1024, Scale: 4,
		Peds: 220, Cars: 130, Parked: 340,
		Roofs: 24, Vehicles: 31, Trees: 18, Particles: 412,
	}
	lines := snap.lines()
	text := strings.Join(lines, "\n")
	for _, want := range []string{"FPS 143.9", "TPS 60.0", "6.95 MS", "WORST 123.4", "UPDATE 0.42", "SIM 0.31", "DRAW  2.10", "BUSY  38%", "IDLE  4.4", "OpenGL", "212 MB", "VSYNC ON", "1536X1024", "HEAP 42 MB", "GC 17", "PEDS 220", "CARS 130", "PARKED 340", "ROOF 24", "CAR 31", "TREE 18", "FX 412"} {
		if !strings.Contains(text, want) {
			t.Errorf("overlay text is missing %q:\n%s", want, text)
		}
	}
	for _, line := range lines {
		if len(line) > 36 {
			t.Errorf("line %q is %d characters, want at most 36 so the card stays narrow", line, len(line))
		}
	}
	snap.VSync = false
	if !strings.Contains(strings.Join(snap.lines(), "\n"), "VSYNC OFF") {
		t.Error("vsync off should say so")
	}
}

func TestFrameColourRatesSmoothness(t *testing.T) {
	t.Parallel()

	rate := func(ms float64) [3]uint8 {
		r, g, b := frameColour(ms)
		return [3]uint8{r, g, b}
	}
	teal, amber, pink := [3]uint8{menuTeal.R, menuTeal.G, menuTeal.B}, [3]uint8{menuAmber.R, menuAmber.G, menuAmber.B}, [3]uint8{menuPink.R, menuPink.G, menuPink.B}
	if rate(6.9) != teal || rate(16.7) != teal {
		t.Error("60 FPS and better should be teal")
	}
	if rate(20) != amber {
		t.Error("a slipping frame should be amber")
	}
	if rate(40) != pink {
		t.Error("a stutter should be pink")
	}
	if graphMaxMs <= targetMs {
		t.Error("the graph must have room above the 60 FPS line")
	}
}

func TestHelpMentionsTheDebugKey(t *testing.T) {
	t.Parallel()

	for _, line := range helpLines {
		if line[0] == "F3" {
			return
		}
	}
	t.Error("the help card does not mention F3")
}
