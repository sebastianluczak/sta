package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	// A day lasts four real minutes at normal speed.
	ticksPerGameHour = 10 * drive.TicksPerSecond
	startHour        = 19.0
	skipHours        = 3

	sunrise = 6.0
	sunset  = 19.0
)

// timeSpeeds are the clock multipliers the T key cycles through: normal, fast and paused.
var timeSpeeds = [...]int{1, 8, 0}

// nightAmbient is the light the artwork was first painted under. albedo divides it out, so lit by it the
// artwork looks as it always did at night and lit by daylight it shows its true colours.
var nightAmbient = [3]float64{0.32, 0.36, 0.50}

type skyKey struct {
	hour    float64
	ambient [3]float32
}

// skyKeys is the ambient light colour through the day; the last key repeats the first so midnight wraps.
var skyKeys = [...]skyKey{
	{0, [3]float32{0.32, 0.36, 0.50}},
	{5, [3]float32{0.32, 0.36, 0.50}},
	{6, [3]float32{0.60, 0.45, 0.55}},
	{7, [3]float32{1.00, 0.72, 0.55}},
	{8.5, [3]float32{1.00, 0.93, 0.82}},
	{12, [3]float32{1.00, 1.00, 1.00}},
	{16.5, [3]float32{1.00, 0.97, 0.88}},
	{18, [3]float32{1.00, 0.78, 0.52}},
	{19, [3]float32{0.95, 0.50, 0.38}},
	{20, [3]float32{0.52, 0.38, 0.52}},
	{21.5, [3]float32{0.32, 0.36, 0.50}},
	{24, [3]float32{0.32, 0.36, 0.50}},
}

// shadowCast is a building shadow: how far it is thrown in world pixels and how dark it is.
type shadowCast struct {
	dx, dy, alpha float64
}

// skyState is everything about the time of day the renderer needs.
type skyState struct {
	ambient [3]float32    // Light level on everything, before any lamp adds to it.
	lamps   float64       // 0 in daylight, 1 once the street lamps are fully on.
	windows float64       // How lit the building windows are.
	shadows [2]shadowCast // The sun's shadow and the moon's; one fades out as the other fades in.
	sun     [4]float32    // Unit vector from the ground towards the sun, then how strongly it shines.
	moon    [4]float32    // The same for the moon.
}

// skyAt describes the sky at an hour of the day, 0 to 24; hours outside that range wrap around.
func skyAt(hour float64) skyState {
	hour = math.Mod(math.Mod(hour, 24)+24, 24)

	var ambient [3]float32
	for i := 1; i < len(skyKeys); i++ {
		from, to := skyKeys[i-1], skyKeys[i]
		if hour > to.hour {
			continue
		}
		t := float32((hour - from.hour) / (to.hour - from.hour))
		for c := range ambient {
			ambient[c] = from.ambient[c] + (to.ambient[c]-from.ambient[c])*t
		}
		break
	}
	brightness := float64(0.2126*ambient[0] + 0.7152*ambient[1] + 0.0722*ambient[2])

	// The sun climbs from east to west, throwing its shadow the opposite way, longer the lower it sits.
	var elevation float64
	var sunDx, sunDy float64
	sunDir := [3]float64{0, 0, 1}
	if day := (hour - sunrise) / (sunset - sunrise); day >= 0 && day <= 1 {
		elevation = math.Sin(math.Pi * day)
		length := 14 + 50*(1-elevation)
		sunDx, sunDy = -math.Cos(math.Pi*day)*length, -math.Sin(math.Pi*day)*length

		// The sun's height above the horizon, kept off zero so even a low sun lights the ground a little.
		up := 0.2 + 0.75*elevation
		across := math.Sqrt(1 - up*up)
		sunDir = [3]float64{math.Cos(math.Pi*day) * across, math.Sin(math.Pi*day) * across, up}
	}
	// The moon sits where the fixed moon shadow says it does: shadows are thrown towards (+5, +7).
	moonDir := [3]float64{-5 / 9.9, -7 / 9.9, 0.55}
	moonNorm := math.Sqrt(moonDir[0]*moonDir[0] + moonDir[1]*moonDir[1] + moonDir[2]*moonDir[2])
	for c := range moonDir {
		moonDir[c] /= moonNorm
	}
	return skyState{
		ambient: ambient,
		lamps:   1 - smoothstep(0.45, 0.8, brightness),
		windows: 1 - smoothstep(0.5, 0.85, brightness),
		shadows: [2]shadowCast{
			{dx: sunDx, dy: sunDy, alpha: 0.38 * smoothstep(0.05, 0.35, elevation)},
			{dx: 5, dy: 7, alpha: 0.3 * (1 - smoothstep(0.02, 0.35, elevation))},
		},
		sun:  [4]float32{float32(sunDir[0]), float32(sunDir[1]), float32(sunDir[2]), float32(smoothstep(0.05, 0.35, elevation))},
		moon: [4]float32{float32(moonDir[0]), float32(moonDir[1]), float32(moonDir[2]), float32(0.35 * (1 - smoothstep(0.02, 0.35, elevation)))},
	}
}

func smoothstep(low, high, x float64) float64 {
	t := min(1, max(0, (x-low)/(high-low)))
	return t * t * (3 - 2*t)
}

// formatClock renders an hour of the day as HH:MM.
func formatClock(hour float64) string {
	minutes := int(math.Mod(hour, 24)*60) % (24 * 60)
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// updateClock advances the time of day and applies the clock keys.
func (g *Game) updateClock() {
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		g.timeSpeed = (g.timeSpeed + 1) % len(timeSpeeds)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) {
		g.hour += skipHours
		g.life.hours += skipHours
	}
	step := clockStep(g.timeSpeed)
	g.hour = math.Mod(g.hour+step, 24)
	g.life.hours += step
}
