// Command simcheck replays the .vmdriver input script straight against the
// simulation, with no window and no rendering, and prints what the game would be
// showing at each snapshot. It is a tuning aid for the screenshot driver only.
package main

import (
	"fmt"
	"math"

	"github.com/sebastianluczak/sta/internal/drive"
)

type script struct {
	name  string
	input drive.Input
	ticks int
}

func main() {
	sim := drive.New()

	// Mirror game.startGame(false): a fresh city, empty wallet and inventory.
	sim.Reset()
	sim.ClearWallet()
	sim.ClearInventory()

	var script []script
	add := func(name string, ticks int, in drive.Input) {
		script = append(script, script{name, in, ticks})
	}
	hold := func(name string, ticks int, throttle, steer int) {
		add(name, ticks, drive.Input{Throttle: throttle, Steer: steer})
	}
	// press mirrors the driver's helper: press, one tick, release, then settle.
	press := func(name string, key string, settle int) {
		switch key {
		case "Enter":
			add(name+" down", 1, drive.Input{Use: true})
		}
		hold(name+" settle", settle, 0, 0)
	}

	_ = press

	// ---- the script under test -------------------------------------------------
	add("boot menu", 60, drive.Input{})
	press("start", "Enter", 90)
	hold("02 run", 170, 1, 0)
	hold("03 run", 90, 1, 0)
	hold("04 run", 60, 1, 0)
	hold("04 coast", 45, 0, 0)
	hold("04 run2", 55, 1, 0)

	// ---------------------------------------------------------------------------

	snap := func(label string) {
		car := sim.Car()
		w := sim.Wanted()
		fmt.Printf("%-12s pos=(%6.1f,%6.1f) ang=%5.2f spd=%6.1f hp=%5.1f stars=%d heat=%5.1f seen=%v cops=%d traffic=%d foot=%v arrest=%.2f\n",
			label, car.X, car.Y, car.Angle, car.Pace(), sim.CarHealth(), w.Stars, w.Heat, w.Seen, len(sim.Cops()), len(sim.Traffic()), sim.OnFoot(), sim.Arrest())
	}

	snap("boot")
	i := 0
	for _, step := range script {
		for range step.ticks {
			sim.Step(step.input)
			i++
		}
		if step.name == "start settle" || len(step.name) > 2 && step.name[:2] == "02" ||
			len(step.name) > 2 && step.name[:2] == "03" || len(step.name) > 2 && step.name[:2] == "04" {
			snap(step.name)
		}
	}
	fmt.Println("ticks:", i, "hour:", 19+float64(i)/600, "dist:", math.Hypot(sim.Car().X-384, sim.Car().Y-544))
}