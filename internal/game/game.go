// Package game adapts the driving simulation to Ebitengine.
package game

import (
	"image"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sebastianluczak/sta/internal/drive"
	"github.com/sebastianluczak/sta/internal/sfx"
)

// Game owns the Ebitengine input and drawing state.
type Game struct {
	sim             *drive.Simulation
	sound           *soundSystem // Nil when there is nowhere to play sound.
	ground          *ebiten.Image
	waterShader     *ebiten.Shader // Animates the sea, river and lake behind the baked land.
	roofShader      *ebiten.Shader // Paints every building's roof.
	lightShader     *ebiten.Shader // Multiplies the light map into the scene.
	lightmap        *ebiten.Image  // Ambient light plus every glow, rebuilt each frame at screen size.
	interior        interiorScene  // Walking into buildings: the camera's move indoors and the insides' artwork.
	lights          lightSprites
	lotLamps        []image.Point
	trees           []tree
	spillShader     *ebiten.Shader // Draws each pool of spilled strawberry drink.
	skids           skidMarks      // The rubber the player's tyres have left on the road.
	sparks          sparkShower
	vehicleSprites  [drive.VehicleModels][drive.VehicleColors]*ebiten.Image
	doorSprites     [drive.VehicleColors]*ebiten.Image
	playerDoor      float64 // How far the player's driver door is still open after getting in: 1 open, 0 shut.
	wasOnFoot       bool
	wasInSea        bool
	mouths          []image.Rectangle // Where rivers open into the sea.
	treeSprites     [len(treeRadii)]*ebiten.Image
	car             *ebiten.Image
	litCar          *ebiten.Image // The car sprite after street lamps have lit it this frame.
	carShader       *ebiten.Shader
	beams           *ebiten.Image
	beamView        *ebiten.Image // The beam after buildings have blocked it this frame.
	beamIndices     []uint16
	pixel           *ebiten.Image // A white pixel, the paint for polygon masks.
	peds            pedSprites
	poleHeads       map[image.Point]*ebiten.Image // Pole sprites keyed by the arm vector from foot to head.
	headlights      *ebiten.Image
	tailLights      *ebiten.Image
	menuLayer       *ebiten.Image // The menu, drawn at native size and scaled up like the HUD.
	menuFont        *text.GoTextFaceSource
	mode            screenMode
	menuSelection   int
	hasGame         bool          // Whether a game has been started, so the menu can offer to resume it.
	minimap         *ebiten.Image // The whole city at a small scale, for the radar card.
	minimapArrow    *ebiten.Image
	perf            perfStats
	wallet          walletDisplay
	repairLot       image.Rectangle // The repair shop's lot.
	signs           []roofSign
	towelSprites    [drive.TowelColors]*ebiten.Image
	umbrellaSprites [drive.TowelColors]*ebiten.Image
	shop            shopState
	dialogue        dialogueState
	console         consoleState
	gunSprites      map[drive.Weapon]*ebiten.Image
	copCar          *ebiten.Image
	mobCar          *ebiten.Image
	sirenLamps      [2]*ebiten.Image
	repairedFlash   float64 // Seconds left of the shop saying a car has just been repaired.
	counts          frameCounts
	shake           float64 // How hard the camera is shaking after a nearby explosion, from 0 to 1.
	helpTimer       float64 // Seconds left before the help card hides itself.
	helpPinned      bool    // The player asked for the help card with H.
	shadersWarm     bool    // The interior shader has been built by the graphics driver.
	zoom            float64
	debugZoom       float64 // A debug multiplier on the camera zoom; plus/minus change it, shift-0 resets it.
	resolution      int     // Render scale: the screen is drawn at drive.Width*resolution by drive.Height*resolution.
	ticks           int
	hour            float64 // Time of day, 0 to 24.
	timeSpeed       int     // Index into timeSpeeds.
	isHeadlightsOn  bool
	boothSprite     *ebiten.Image
	banner          banner      // The latest word on a mission.
	scores          scoreboard  // The player's high scores, kept in a file between games.
	life            lifeTracker // How the current life is going, and how the last one ended.
}

var _ ebiten.Game = (*Game)(nil)

// New creates the free-roam city and its procedural artwork.
func New() (*Game, error) {
	shader, err := newCarShader()
	if err != nil {
		return nil, err
	}
	water, err := newWaterShader()
	if err != nil {
		return nil, err
	}
	lightShader, err := newLightShader()
	if err != nil {
		return nil, err
	}
	spill, err := newSpillShader()
	if err != nil {
		return nil, err
	}
	menuFont, err := newMenuFont()
	if err != nil {
		return nil, err
	}
	roofShader, err := newRoofShader()
	if err != nil {
		return nil, err
	}
	vehicleSprites := newVehicleSprites()
	towels, umbrellas := newTowelSprites()
	sim := drive.New()
	interior, err := newInteriorScene(sim.City())
	if err != nil {
		return nil, err
	}
	ground := drawCity(sim.City())
	front, rear := drawLamps()
	beams := drawBeams()
	pixel := ebiten.NewImage(1, 1)
	pixel.Fill(color.White)
	return &Game{
		sim:             sim,
		sound:           newSoundSystem(audio.NewContext(sfx.SampleRate), sim.City()),
		ground:          ground,
		waterShader:     water,
		roofShader:      roofShader,
		lightShader:     lightShader,
		interior:        interior,
		lights:          newLightSprites(),
		lotLamps:        lotLamps(sim.City()),
		repairLot:       shopLot(sim.City()),
		signs:           newSigns(sim.City(), menuFont),
		towelSprites:    towels,
		umbrellaSprites: umbrellas,
		gunSprites:      newGunSprites(),
		copCar:          ebiten.NewImageFromImage(renderPoliceCar()),
		mobCar:          ebiten.NewImageFromImage(renderMobCar()),
		sirenLamps:      newSirenLamps(),
		trees:           parkTrees(sim.City()),
		spillShader:     spill,
		sparks:          newSparkShower(),
		vehicleSprites:  vehicleSprites,
		doorSprites:     newDoorSprites(),
		mouths:          riverMouths(sim.City()),
		treeSprites:     newTreeSprites(),
		car:             vehicleSprites[drive.PlayerModel][drive.PlayerColour],
		litCar:          ebiten.NewImage(carWidth, carHeight),
		carShader:       shader,
		beams:           beams,
		beamView:        ebiten.NewImage(beams.Bounds().Dx(), beams.Bounds().Dy()),
		beamIndices:     fanIndices(beamRays),
		pixel:           pixel,
		peds:            newPedSprites(),
		poleHeads:       newPoleSprites(sim.City().Poles),
		headlights:      front,
		tailLights:      rear,
		minimap:         ebiten.NewImageFromImage(renderMinimap(sim.City())),
		minimapArrow:    newMinimapArrow(),
		menuLayer:       ebiten.NewImage(drive.Width, drive.Height),
		menuFont:        menuFont,
		mode:            screenMenu,
		zoom:            1,
		debugZoom:       1,
		hour:            startHour,
		resolution:      defaultResolution,
		scores:          loadScoreboard(),
		boothSprite:     newBoothSprite(),
		isHeadlightsOn:  true,
	}, nil
}

// Update reads the controls and advances the simulation by one tick.
func (g *Game) Update() error {
	started := time.Now()
	defer func() { g.perf.recordUpdate(time.Since(started)) }()
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		g.perf.enabled = !g.perf.enabled
	}
	g.updateTitle()
	g.updateDebugZoom()
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.sound.toggleMute()
	}
	if g.mode == screenMenu {
		return g.updateMenu()
	}
	if g.mode == screenShop {
		return g.updateShop()
	}
	if g.mode == screenDialogue {
		return g.updateDialogue()
	}
	if g.mode == screenConsole {
		return g.updateConsole()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackquote) {
		g.openConsole()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.openMenu()
		return nil
	}
	g.updateClock()
	g.updateHelp(inpututil.IsKeyJustPressed(ebiten.KeyH))
	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		g.sound.beep(sfx.Switch)
		g.isHeadlightsOn = !g.isHeadlightsOn
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.sim.Reset()
		g.skids = skidMarks{}
		g.sound.reset()
		g.sound.getIn()
		g.zoom = 1
		g.debugZoom = 1
		g.playerDoor, g.wasOnFoot = 0, false
		g.wallet = walletDisplay{shown: float64(g.sim.Coins())}
		return nil
	}

	up := ebiten.IsKeyPressed(ebiten.KeyUp) || ebiten.IsKeyPressed(ebiten.KeyW)
	down := ebiten.IsKeyPressed(ebiten.KeyDown) || ebiten.IsKeyPressed(ebiten.KeyS)
	left := ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA)
	right := ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD)
	use := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || inpututil.IsKeyJustPressed(ebiten.KeyF)
	if _, atShop := g.sim.ShopNearby(); use && atShop {
		g.openShop()
		return nil
	}
	g.sim.SetDaytime(g.hour >= sunrise && g.hour < sunset)
	if g.dryFire(inpututil.IsKeyJustPressed(ebiten.KeySpace)) {
		g.sound.beep(sfx.DryClick)
	}
	fire, nextWeapon, selected := combatKeys(ebiten.IsKeyPressed, inpututil.IsKeyJustPressed)
	simStarted := time.Now()
	g.sim.Step(drive.Input{Throttle: axis(up, down), Steer: axis(right, left), Handbrake: ebiten.IsKeyPressed(ebiten.KeySpace), Use: use, Fire: fire, NextWeapon: nextWeapon, Select: selected})
	g.perf.simLast = time.Since(simStarted)
	if _, open := g.sim.Dialogue(); open && g.mode == screenPlaying {
		g.openDialogue()
		return nil
	}
	for _, splash := range g.sim.Splashes() {
		g.sparks.drinkBurst(splash.X, splash.Y)
	}
	if g.wasOnFoot && !g.sim.OnFoot() {
		g.playerDoor = 1
	}
	g.playerDoor = max(0, g.playerDoor-3.0/drive.TicksPerSecond)
	g.wasOnFoot = g.sim.OnFoot()
	g.updateInterior()
	g.updateHeals()
	recorded := g.life.recorded
	g.checkDeath()
	g.soundDeath(!recorded && g.life.recorded)
	g.handleMissionEvents()
	for _, hit := range g.sim.Impacts() {
		g.sparks.burst(hit)
	}
	for _, payout := range g.sim.Payouts() {
		g.wallet.payout(payout)
	}
	for _, purchase := range g.sim.Purchases() {
		g.wallet.spend(purchase)
	}
	for _, repair := range g.sim.Repairs() {
		g.sparks.repairBurst(repair.X, repair.Y)
		g.repairedFlash = repairedSeconds
	}
	g.repairedFlash = max(0, g.repairedFlash-1.0/drive.TicksPerSecond)
	g.wallet.step(g.sim.Coins())
	g.handleExplosions()
	g.handleCombatEvents()
	g.emitEffects()
	g.emitWaterEffects()
	g.updateSound()
	g.updateSkids()
	g.sparks.step()
	if busted, seconds := g.sim.Busted(); busted && seconds >= drive.BustedSeconds {
		g.startGame(true)
		return nil
	}
	if wasted, seconds := g.sim.Wasted(); wasted && seconds >= drive.WastedSeconds {
		g.startGame(true)
		return nil
	}
	g.zoom = easeZoom(g.zoom, zoomForSpeed(g.sim.Viewpoint().Pace()))
	return nil
}

// Draw scrolls the world under the car, zoomed out by speed, while keeping the HUD in screen space.
// The scene is drawn flat-lit, the light map multiplies the lighting into it, then the things that sit above
// or glow on top of that light are drawn: roofs, lit windows, the car, lamp heads and finally the HUD.
func (g *Game) Draw(screen *ebiten.Image) {
	started := time.Now()
	defer func() { g.perf.recordDraw(started, time.Since(started)) }()
	g.counts = frameCounts{}
	if !g.shadersWarm {
		g.warmShaders()
		g.shadersWarm = true
	}
	car := g.sim.Viewpoint()
	isDriving := !g.sim.OnFoot()
	sky := skyAt(g.hour)
	zoom := g.zoom * g.debugZoom * float64(g.resolution)
	if t := g.interior.eased(); t > 0 && g.interior.active < len(g.interior.slots) {
		car, zoom = interiorCamera(car, g.sim.City().Interiors[g.interior.active], zoom, t)
	}
	camera := newCameraView(car, zoom, screen.Bounds())
	if g.mode == screenPlaying {
		unit, _, _, _ := hudSizes(screen.Bounds().Dy())
		dx, dy := shakeOffset(g.shake, g.ticks, unit)
		camera.centerX += dx
		camera.centerY += dy
	}
	filter := worldFilter(camera.zoom)
	var view ebiten.GeoM
	view.Translate(-car.X, -car.Y)
	view.Scale(camera.zoom, camera.zoom)
	view.Translate(camera.centerX, camera.centerY)

	g.drawSea(screen, view, g.sim.City().Bounds)
	worldOpts := ebiten.DrawImageOptions{GeoM: view, Filter: filter}
	screen.DrawImage(g.ground, &worldOpts)
	g.drawSpills(screen, view, camera.visible, sky)
	g.drawSkids(screen, view, camera.visible)
	g.drawTowels(screen, view, camera.visible, filter)
	g.drawShadows(screen, view, camera.visible, sky)
	g.drawTrees(screen, view, camera.visible, filter)
	g.drawPedestrians(screen, car, view, filter)
	if !g.walkerIndoors() {
		g.drawWalker(screen, view, filter, [3]float32{1, 1, 1})
		g.drawGunInHand(screen, view, filter, [3]float32{1, 1, 1})
	}
	g.drawCops(screen, view, camera.visible, filter)
	g.drawVehicles(screen, view, camera.visible, filter)

	g.drawLighting(screen, car, view, camera, sky)

	g.drawRoofs(screen, view, camera.visible, sky)
	g.drawSigns(screen, view, camera.visible, sky)
	g.drawBooths(screen, view, camera.visible, filter, sky)
	g.drawUmbrellas(screen, view, camera.visible, filter, sky)
	g.drawEmissive(screen, car, view, camera, filter, sky)
	g.drawInterior(screen, view, filter, sky)
	g.drawVehicleLamps(screen, view, camera.visible, filter, sky)
	g.drawSirenLamps(screen, view, camera.visible, filter)

	if isDriving {
		g.lightCar(car, sky, propTint(sky))
		sink := g.sim.Sinking()
		carOpts := carTransform(car.Angle, camera.zoom*sinkScale(sink), camera.centerX, camera.centerY, -carWidth/2, -carHeight/2)
		carOpts.Filter = filter
		bodyOpts := carOpts
		burned := 0.0
		if left, burning := g.sim.CarBurning(); burning {
			burned = burnSeconds - left
		}
		scorch := float32(char(burned, false))
		sr, sg, sb := sinkTint(sink)
		bodyOpts.ColorScale.Scale(scorch*sr, scorch*sg, scorch*sb, 1)
		screen.DrawImage(g.litCar, &bodyOpts)
		if g.playerDoor > 0.01 {
			_, colour := g.sim.CarStyle()
			door := doorTransform(car.X, car.Y, car.Angle, g.playerDoor, view)
			door.Filter = filter
			tint := propTint(sky)
			door.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
			screen.DrawImage(g.doorSprites[colour], &door)
		}
		if isRunning := g.sim.CarHealth() > 0; isRunning {
			if g.isHeadlightsOn {
				screen.DrawImage(g.headlights, &carOpts)
			}
			if g.isHeadlightsOn || car.IsBraking {
				if !car.IsBraking {
					carOpts.ColorScale.ScaleAlpha(0.45)
				}
				screen.DrawImage(g.tailLights, &carOpts)
			}
		}
	}
	g.drawSparks(screen, view, camera.visible)
	g.drawBullets(screen, view, camera.visible)
	g.drawRings(screen, view)
	g.drawPoleHeads(screen, car, view, filter, sky)
	g.drawPopups(screen, view)
	g.drawSaid(screen, view)
	g.drawMarkers(screen, view)

	switch g.mode {
	case screenMenu:
		g.drawMenu(screen)
	case screenShop:
		g.drawShop(screen)
	case screenDialogue:
		g.drawDialogue(screen)
	case screenConsole:
		g.drawConsole(screen)
	default:
		g.drawHUD(screen, sky)
		g.drawWasted(screen)
		g.drawBusted(screen)
	}
	g.drawDebug(screen)
}

// Layout renders at the chosen resolution and lets Ebitengine scale it to the window.
func (g *Game) Layout(_, _ int) (int, int) {
	return drive.Width * g.resolution, drive.Height * g.resolution
}

// lightCar redraws litCar from the plain sprite, lit by the sky and by the street lamps beside the car.
func (g *Game) lightCar(car drive.Car, sky skyState, ambient [3]float32) {
	g.litCar.Clear()
	model, colour := g.sim.CarStyle()
	g.litCar.DrawRectShader(carWidth, carHeight, g.carShader, &ebiten.DrawRectShaderOptions{
		Images: [4]*ebiten.Image{g.vehicleSprites[model][colour]},
		Uniforms: map[string]any{
			"Lamps":     carLampUniform(g.sim.City(), car),
			"Ambient":   ambient[:],
			"LampPower": float32(sky.lamps),
		},
	})
}

func carTransform(angle, zoom, centerX, centerY, x, y float64) ebiten.DrawImageOptions {
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(x, y)
	opts.GeoM.Rotate(angle)
	opts.GeoM.Scale(zoom, zoom)
	opts.GeoM.Translate(centerX, centerY)
	return opts
}

func axis(positive, negative bool) int {
	switch {
	case positive == negative:
		return 0
	case positive:
		return 1
	default:
		return -1
	}
}

func fill(dst *ebiten.Image, rect image.Rectangle, ink color.Color) {
	vector.FillRect(
		dst,
		float32(rect.Min.X),
		float32(rect.Min.Y),
		float32(rect.Dx()),
		float32(rect.Dy()),
		ink,
		false,
	)
}
