package game

import (
	"errors"
	"image"
	"io"
	"math"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

func TestRingSampleRingsTwiceThenPauses(t *testing.T) {
	t.Parallel()

	peak := func(from, to float64) float64 {
		best := 0.0
		for t := from; t < to; t += 1.0 / 44100 {
			best = math.Max(best, math.Abs(ringSample(t)))
		}
		return best
	}
	if p := peak(0.02, 0.38); p < 0.15 {
		t.Errorf("the first burst peaks at %v, want an audible bell", p)
	}
	if p := peak(0.62, 0.98); p < 0.15 {
		t.Errorf("the second burst peaks at %v, want an audible bell", p)
	}
	for _, quiet := range [][2]float64{{0.41, 0.59}, {1.01, ringPeriod - 0.01}} {
		if p := peak(quiet[0], quiet[1]); p != 0 {
			t.Errorf("between %v and %v the phone makes a sound of %v, want silence", quiet[0], quiet[1], p)
		}
	}
	if p := peak(0, ringPeriod); p > 0.5 {
		t.Errorf("the ring peaks at %v, loud enough to clip", p)
	}
	for _, at := range []float64{0.1, 0.7, 2.2} {
		if a, b := ringSample(at), ringSample(at+ringPeriod); math.Abs(a-b) > 1e-9 {
			t.Errorf("the ring differs from one cycle to the next at %v: %v, %v", at, a, b)
		}
	}
	if math.Abs(ringSample(0)) > 1e-9 || math.Abs(ringSample(0.4-1e-6)) > 0.01 {
		t.Error("a burst starts or ends with a click")
	}
}

func TestPhoneRingStreamsStereoAudio(t *testing.T) {
	t.Parallel()

	r := &phoneRing{}
	buf := make([]byte, 8*4410) // A tenth of a second.
	n, err := r.Read(buf)
	if n != len(buf) || err != nil {
		t.Fatalf("Read = %d, %v; want the whole buffer and no error: the ring never ends", n, err)
	}
	loud := false
	for i := 0; i < len(buf); i += 8 {
		if string(buf[i:i+4]) != string(buf[i+4:i+8]) {
			t.Fatal("the two channels differ")
		}
		loud = loud || buf[i+3] != 0 && buf[i+3] != 0x80
	}
	if !loud {
		t.Error("the first tenth of a second is silent")
	}
	if r.pos != 4410 {
		t.Errorf("stream is at %d samples, want 4410", r.pos)
	}
	if n, _ := r.Read(make([]byte, 7)); n != 0 {
		t.Errorf("a buffer too short for one sample read %d bytes", n)
	}
}

func TestJinglesPlayOnceAndEnd(t *testing.T) {
	t.Parallel()

	for name, notes := range map[string][]note{"pass": passJingle, "fail": failJingle} {
		length := jingleLength(notes)
		if length < 0.3 || length > 1.5 {
			t.Errorf("%s jingle lasts %v seconds", name, length)
		}
		j := &jingle{notes: notes}
		total, buf := 0, make([]byte, 8*1000)
		for {
			n, err := j.Read(buf)
			total += n
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil || total > 8*44100*3 {
				t.Fatalf("%s: read error %v after %d bytes", name, err, total)
			}
		}
		if want := int(length * 44100 * 8); math.Abs(float64(total-want)) > 8*2 {
			t.Errorf("%s jingle is %d bytes, want about %d", name, total, want)
		}
		peak := 0.0
		for t := 0.0; t < length; t += 1.0 / 44100 {
			peak = math.Max(peak, math.Abs(jingleSample(notes, t)))
		}
		if peak < 0.1 || peak > 0.5 {
			t.Errorf("%s jingle peaks at %v", name, peak)
		}
		if jingleSample(notes, length+1) != 0 {
			t.Errorf("%s jingle makes a sound after it has ended", name)
		}
	}
	if passJingle[len(passJingle)-1].freq <= passJingle[0].freq || failJingle[len(failJingle)-1].freq >= failJingle[0].freq {
		t.Error("the pass jingle should rise and the fail jingle fall")
	}
}

func TestRingVolumeFallsWithDistance(t *testing.T) {
	t.Parallel()

	if v := ringVolume(0); v <= 0.5 || v > 1 {
		t.Errorf("volume beside the phone is %v", v)
	}
	if ringVolume(ringAudible) != 0 || ringVolume(ringAudible*3) != 0 {
		t.Error("a phone further off than it can be heard has volume")
	}
	previous := ringVolume(0)
	for d := 10.0; d <= ringAudible; d += 10 {
		v := ringVolume(d)
		if v > previous {
			t.Fatalf("volume rises with distance at %v", d)
		}
		previous = v
	}
	if ringVolume(300) >= ringVolume(100) {
		t.Error("a phone three hundred pixels off should be quieter than one a hundred off")
	}
}

func TestEdgeArrowPointsAtWhatIsOffTheScreen(t *testing.T) {
	t.Parallel()

	const w, h, margin = 1000.0, 600.0, 50.0
	if _, _, _, off := edgeArrow(500, 300, w, h, margin); off {
		t.Error("the middle of the screen wants an arrow")
	}
	if x, y, _, off := edgeArrow(930, 100, w, h, margin); off || x != 930 || y != 100 {
		t.Errorf("a spot just inside the margins got an arrow at (%v, %v)", x, y)
	}
	cases := []struct {
		name   string
		x, y   float64
		wantX  float64
		wantY  float64
		angle  float64
		approx bool
	}{
		{"far to the right", 5000, 300, w - margin, 300, 0, false},
		{"far to the left", -5000, 300, margin, 300, math.Pi, false},
		{"far above", 500, -5000, 500, margin, -math.Pi / 2, false},
		{"far below", 500, 5000, 500, h - margin, math.Pi / 2, false},
	}
	for _, tt := range cases {
		x, y, angle, off := edgeArrow(tt.x, tt.y, w, h, margin)
		if !off || math.Abs(x-tt.wantX) > 1e-6 || math.Abs(y-tt.wantY) > 1e-6 || math.Abs(math.Abs(angle)-math.Abs(tt.angle)) > 1e-6 {
			t.Errorf("%s: arrow at (%.1f, %.1f) facing %.2f, want (%.1f, %.1f) facing %.2f", tt.name, x, y, angle, tt.wantX, tt.wantY, tt.angle)
		}
	}
	// A diagonal goal gets an arrow on the edge it is nearer, and always inside the margins.
	for _, p := range [][2]float64{{4000, 3000}, {-3000, -4000}, {1500, -200}, {-200, 700}} {
		x, y, angle, off := edgeArrow(p[0], p[1], w, h, margin)
		if !off || x < margin-1e-6 || x > w-margin+1e-6 || y < margin-1e-6 || y > h-margin+1e-6 {
			t.Errorf("goal %v: arrow at (%.1f, %.1f), outside the margins", p, x, y)
		}
		if want := math.Atan2(p[1]-h/2, p[0]-w/2); math.Abs(angle-want) > 1e-9 {
			t.Errorf("goal %v: arrow faces %.3f, want %.3f", p, angle, want)
		}
	}
}

func TestMinimapBlipsStayOnTheCard(t *testing.T) {
	t.Parallel()

	crop := image.Rect(500, 400, 500+minimapViewW, 400+minimapViewH)
	middleX := float64(crop.Min.X+crop.Max.X-2*minimapMargin) / 2 * minimapScale
	middleY := float64(crop.Min.Y+crop.Max.Y-2*minimapMargin) / 2 * minimapScale
	fx, fy, pinned := minimapBlip(middleX, middleY, crop)
	if pinned || math.Abs(fx-0.5) > 0.01 || math.Abs(fy-0.5) > 0.01 {
		t.Errorf("the middle of the card is at (%.2f, %.2f) pinned=%v", fx, fy, pinned)
	}
	for _, p := range [][2]float64{{-9000, 300}, {99999, 99999}, {middleX, -50000}, {middleX + 20000, middleY}} {
		fx, fy, pinned := minimapBlip(p[0], p[1], crop)
		if !pinned || fx < 0.06 || fx > 0.94 || fy < 0.06 || fy > 0.94 {
			t.Errorf("a marker at %v is at (%.2f, %.2f) pinned=%v, want it pinned just inside the card", p, fx, fy, pinned)
		}
	}
}

func TestFormatTimer(t *testing.T) {
	t.Parallel()

	for seconds, want := range map[float64]string{600: "10:00", 90.2: "1:31", 59: "0:59", 0.2: "0:01", 0: "0:00", -5: "0:00"} {
		if got := formatTimer(seconds); got != want {
			t.Errorf("formatTimer(%v) = %q, want %q", seconds, got, want)
		}
	}
}

func TestBannersTellTheStoryOfAMission(t *testing.T) {
	t.Parallel()

	passed := bannerFor(drive.MissionEvent{Kind: drive.MissionPassed, Title: "CHOP SHOP", Reward: 1400})
	if passed.title != "MISSION PASSED" || passed.detail != "+1,400 COINS" || passed.left <= 0 {
		t.Errorf("passed banner %+v", passed)
	}
	failed := bannerFor(drive.MissionEvent{Kind: drive.MissionFailed, Title: "CHOP SHOP", Reason: "OUT OF TIME"})
	if failed.title != "MISSION FAILED" || failed.detail != "OUT OF TIME" || failed.ink != menuPink {
		t.Errorf("failed banner %+v", failed)
	}
	started := bannerFor(drive.MissionEvent{Kind: drive.MissionStarted, Title: "WAREHOUSE JOB"})
	if started.title != "NEW MISSION" || started.detail != "WAREHOUSE JOB" {
		t.Errorf("started banner %+v", started)
	}
	if started.left >= passed.left {
		t.Error("the news that a mission has begun should not linger as long as how it ended")
	}
}

func TestBannerFadesInAndOut(t *testing.T) {
	t.Parallel()

	if bannerAlpha(0, 4) != 0 || bannerAlpha(1, 0) != 0 {
		t.Error("a finished or empty banner is visible")
	}
	if a := bannerAlpha(4, 4); a != 0 {
		t.Errorf("a banner that has only just appeared is already at %v", a)
	}
	if a := bannerAlpha(3.9, 4); a <= 0 || a >= 1 {
		t.Errorf("a banner a tenth of a second old is at %v, want fading in", a)
	}
	if a := bannerAlpha(2, 4); a != 1 {
		t.Errorf("a banner in mid-life is at %v, want full", a)
	}
	if a := bannerAlpha(0.3, 4); a <= 0 || a >= 1 {
		t.Errorf("a banner about to go is at %v, want fading out", a)
	}
}

func TestBannerClockRunsDown(t *testing.T) {
	t.Parallel()

	g := newMenuTestGame()
	g.banner = banner{title: "X", left: 1, total: 1}
	for range drive.TicksPerSecond / 2 {
		g.handleMissionEvents()
	}
	if g.banner.left < 0.49 || g.banner.left > 0.51 {
		t.Errorf("a banner has %v seconds left after half a second, want 0.5", g.banner.left)
	}
	for range 2 * drive.TicksPerSecond {
		g.handleMissionEvents()
	}
	if g.banner.left != 0 {
		t.Errorf("a banner has %v seconds left", g.banner.left)
	}
}

func TestStoppingARingThatNeverStartedIsHarmless(t *testing.T) {
	t.Parallel()

	g := newMenuTestGame()
	g.mode = screenPlaying
	g.updateRing()
	g.stopRing()
	if g.ring != nil {
		t.Error("a ring player appeared with nothing ringing")
	}
}

func TestMarkerColoursAreDistinct(t *testing.T) {
	t.Parallel()

	seen := map[[3]uint8]drive.MarkerKind{}
	for _, kind := range []drive.MarkerKind{drive.MarkerGoal, drive.MarkerTarget, drive.MarkerPhone} {
		ink := markerInk(kind)
		key := [3]uint8{ink.R, ink.G, ink.B}
		if other, clash := seen[key]; clash {
			t.Errorf("marker kinds %v and %v share a colour", kind, other)
		}
		seen[key] = kind
	}
}

func TestBoothSpriteMatchesTheCityBooths(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	sprite := newBoothSprite()
	for i, booth := range city.Booths {
		if booth.Rect.Dx() != boothPixels || booth.Rect.Dy() != boothPixels {
			t.Fatalf("booth %d is %v, but the sprite is %d square", i, booth.Rect.Size(), boothPixels)
		}
	}
	if sprite.Bounds().Dx() != boothPixels || sprite.Bounds().Dy() != boothPixels {
		t.Errorf("sprite is %v", sprite.Bounds())
	}
}

func TestMinimapShowsEveryBooth(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	img := renderMinimap(city)
	for i, booth := range city.Booths {
		x, y := booth.Centre()
		if got := img.RGBAAt(int(x)/minimapScale+minimapMargin, int(y)/minimapScale+minimapMargin); got != minimapBooth {
			t.Errorf("booth %d at (%.0f, %.0f) is %v on the map, want %v", i, x, y, got, minimapBooth)
		}
	}
}

func TestAnswerAndMissionLabels(t *testing.T) {
	t.Parallel()

	if got := interactionLabel(drive.Interaction{Kind: drive.InteractAnswer}); got != "ANSWER PHONE" {
		t.Errorf("answer prompt %q", got)
	}
	if payoutLabel(drive.PayoutMission) != "MISSION" {
		t.Errorf("mission payout label %q", payoutLabel(drive.PayoutMission))
	}
}
