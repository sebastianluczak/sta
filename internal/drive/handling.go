package drive

import "math"

// The car is an arcade bicycle: the front tyres limit how fast it can turn, the rear tyres limit how far it can slide
// sideways, and both lose grip on loose ground. All grips are sideways accelerations in pixels per second squared.
const (
	frontGrip = 330.0 // Past this the front tyres wash out: the car turns less than it is steered and runs wide.
	rearGrip  = 400.0 // Higher than the front, so an ordinary car understeers rather than spins.
	// gripSpeedFloor is the speed below which the front grip stops tightening the turn: a crawling car turns freely.
	gripSpeedFloor = 40.0

	brakeRearLoss    = 0.35 // Share of rear grip lost under full braking, as weight moves to the front.
	handbrakeRear    = 0.12 // Share of rear grip left with the handbrake up: the back end lets go.
	handbrakeYaw     = 0.5  // Extra front grip the handbrake lets the car turn on, as the tail swings round.
	driftKeep        = 0.7  // Share of the sideways speed grip removes that becomes forward speed instead of being lost.
	handbrakeDrag    = 95.0 // Slowing from the locked rear wheels, in pixels per second squared.
	sandGripShare    = 0.6  // Grip on sand, as a share of the road's.
	seaGripShare     = 0.35 // Grip in the sea.
	skidSlide        = 14.0 // Scrubbing speed, in pixels per second, below which the tyres are not marking the road.
	skidFull         = 60.0 // How much more than that makes the tyres scream and the marks black.
	lockedScrub      = 0.6  // How much of its pace a car with its rear wheels locked drags them across the road.
	steerFullAtSpeed = 45.0 // Speed at which the wheel has its full effect: slower, the car turns less.
)

// Stats is how a body style drives: its top speed, engine, brakes, tyres and steering, in pixels and seconds. The
// handling constants above are the sports car's, which is the baseline the other styles are varied around.
type Stats struct {
	TopSpeed  float64 // Top forward speed on the road, in pixels per second.
	Accel     float64 // Engine acceleration, in pixels per second squared.
	Brake     float64 // Braking deceleration, in pixels per second squared.
	Drag      float64 // Coasting deceleration, in pixels per second squared.
	Reverse   float64 // Top reverse speed, in pixels per second.
	TurnRate  float64 // Most the car can turn in a second, in radians.
	FrontGrip float64 // Sideways acceleration the front tyres hold before they wash out.
	RearGrip  float64 // Sideways acceleration the rear tyres hold; higher than the front, so the car understeers.
}

// carStats is the handling of each body style, in the order the game numbers them: sedan, hatch, van, sports, pickup,
// wagon, compact. The sports car keeps the original handling constants, so the player's first car drives exactly as
// it always has; the others are varied around it.
var carStats = [VehicleModels]Stats{
	{TopSpeed: 118, Accel: 115, Brake: 235, Drag: 65, Reverse: 50, TurnRate: 3.6, FrontGrip: 315, RearGrip: 385},                                    // Sedan
	{TopSpeed: 122, Accel: 122, Brake: 240, Drag: 65, Reverse: 52, TurnRate: 3.7, FrontGrip: 325, RearGrip: 395},                                    // Hatch
	{TopSpeed: 100, Accel: 95, Brake: 215, Drag: 60, Reverse: 45, TurnRate: 3.0, FrontGrip: 300, RearGrip: 370},                                     // Van
	{TopSpeed: MaxSpeed, Accel: accel, Brake: brake, Drag: drag, Reverse: maxReverse, TurnRate: turnRate, FrontGrip: frontGrip, RearGrip: rearGrip}, // Sports
	{TopSpeed: 110, Accel: 105, Brake: 225, Drag: 62, Reverse: 48, TurnRate: 3.2, FrontGrip: 305, RearGrip: 375},                                    // Pickup
	{TopSpeed: 120, Accel: 112, Brake: 230, Drag: 64, Reverse: 50, TurnRate: 3.4, FrontGrip: 315, RearGrip: 385},                                    // Wagon
	{TopSpeed: 126, Accel: 124, Brake: 242, Drag: 66, Reverse: 54, TurnRate: 3.8, FrontGrip: 330, RearGrip: 400},                                    // Compact
}

// Pace is how fast the car is really travelling, in pixels per second, whichever way it is pointing.
func (c Car) Pace() float64 { return math.Hypot(c.Speed, c.Slide) }

// Health is how much of the car is left, from MaxHealth down to zero.
func (c Car) Health() float64 { return MaxHealth - min(MaxHealth, c.Damage) }

// Skid is how hard the tyres are scrubbing the road, from 0 when they grip to 1 when they scream: by sliding sideways,
// or by dragging locked rear wheels along while the car is moving.
func (c Car) Skid() float64 {
	scrub := math.Abs(c.Slide)
	if c.Handbrake {
		scrub = max(scrub, c.Pace()*lockedScrub)
	}
	return clamp((scrub-skidSlide)/skidFull, 0, 1)
}

// Skidding reports whether the tyres are scrubbing enough to leave marks and squeal.
func (c Car) Skidding() bool { return c.Skid() > 0 }

// Velocity is the car's movement in pixels per second: along its heading by Speed, and to its right by Slide.
func (c Car) Velocity() (vx, vy float64) {
	sin, cos := math.Sincos(c.Angle)
	return cos*c.Speed - sin*c.Slide, sin*c.Speed + cos*c.Slide
}

// travel is the unit vector the car is moving along, or the way it points when it is hardly moving.
func (c Car) travel() (dx, dy float64) {
	vx, vy := c.Velocity()
	if pace := math.Hypot(vx, vy); pace > 1e-6 {
		return vx / pace, vy / pace
	}
	sin, cos := math.Sincos(c.Angle)
	return cos, sin
}

// ground is what the car is driving on.
type ground int

const (
	groundRoad ground = iota
	groundSand
	groundWater
)

// roll moves a car one tick across open ground: the engine, brakes and handbrake, the steering and the tyres' grip,
// and then the move itself. Walls and other cars are the caller's business. throttle is what the engine gets, which is
// nothing for a dead or drowned car, and stats is the car's handling.
func roll(car Car, input Input, throttle int, stats Stats, on ground) Car {
	top := topSpeed(car.Model, car.Health())
	if on == groundSand {
		top *= sandShare
	}
	braking := car.Speed*float64(throttle) < 0
	car.IsBraking = braking || input.Handbrake
	car.Handbrake = input.Handbrake
	car.Speed = updateSpeed(car.Speed, throttle, top, stats)
	if input.Handbrake {
		car.Speed = math.Copysign(max(0, math.Abs(car.Speed)-handbrakeDrag*stepSeconds), car.Speed)
	}
	grip := 1.0
	switch {
	case on == groundWater:
		grip = seaGripShare
		car.Speed = math.Copysign(math.Max(0, math.Abs(car.Speed)-seaDrag*stepSeconds), car.Speed)
	case on == groundSand && throttle == 0:
		grip = sandGripShare
		car.Speed = math.Copysign(math.Max(0, math.Abs(car.Speed)-sandDrag*stepSeconds), car.Speed)
	case on == groundSand:
		grip = sandGripShare
		if math.Abs(car.Speed) > top {
			car.Speed = math.Copysign(top, car.Speed) // Driving onto sand from a road at speed: the sand grabs the car.
		}
	}
	car.Angle, car.Speed, car.Slide = steerAndSlide(car.Angle, car.Speed, car.Slide, handling{
		steer: float64(input.Steer), braking: braking, handbrake: input.Handbrake, grip: grip, stats: stats,
	})
	vx, vy := car.Velocity()
	car.X += vx * stepSeconds
	car.Y += vy * stepSeconds
	return car
}

// handling is one tick's inputs to the tyres.
type handling struct {
	steer     float64 // -1 to 1.
	braking   bool    // The throttle opposes the way the car is rolling.
	handbrake bool
	grip      float64 // Share of the road's grip the ground gives: 1 on tarmac.
	stats     Stats   // The car's handling.
}

// steerAndSlide turns the car and lets its sideways speed bleed away, returning the new heading, forward speed and
// sideways speed after one tick. Speed arrives with the engine and brakes already applied.
func steerAndSlide(angle, speed, slide float64, h handling) (newAngle, newSpeed, newSlide float64) {
	pace := math.Hypot(speed, slide)
	frontLimit := h.stats.FrontGrip * h.grip
	if h.handbrake {
		frontLimit *= 1 + handbrakeYaw
	}
	yaw := min(h.stats.TurnRate, frontLimit/max(pace, gripSpeedFloor))
	direction := 1.0
	if speed < 0 {
		direction = -1
	}
	yaw *= clamp(h.steer, -1, 1) * clamp(pace/steerFullAtSpeed, 0, 1) * direction

	// The car's velocity stays where it was in the world while the car turns under it, which is what makes sideways
	// speed: rotate it into the new heading.
	turn := yaw * stepSeconds
	sin, cos := math.Sincos(turn)
	speed, slide = speed*cos+slide*sin, slide*cos-speed*sin

	rear := h.stats.RearGrip * h.grip
	switch {
	case h.handbrake:
		rear *= handbrakeRear
	case h.braking:
		rear *= 1 - brakeRearLoss
	}
	before := slide
	slide = math.Copysign(max(0, math.Abs(slide)-rear*stepSeconds), slide)
	if slide != before {
		// Grip swings the car's momentum round to its heading rather than throwing it away: the same pace, less sideways.
		forward := math.Sqrt(max(0, speed*speed+before*before-slide*slide))
		speed += (math.Copysign(forward, direction) - speed) * driftKeep
	}
	return math.Remainder(angle+turn, 2*math.Pi), speed, slide
}
