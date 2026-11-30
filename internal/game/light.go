package game

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	lotLampReach = 26
	tailReach    = 16
	windowWidth  = 3
	windowHeight = 2
)

//go:embed light.kage
var lightShaderSource []byte

func newLightShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(lightShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile light shader: %w", err)
	}
	return shader, nil
}

// multiplyBlend scales what is already on screen by the incoming colour, which is how the light map lights the scene.
var multiplyBlend = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorDestinationColor,
	BlendFactorSourceAlpha:      ebiten.BlendFactorZero,
	BlendFactorDestinationRGB:   ebiten.BlendFactorZero,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// lightSprites are the soft glows and emissive details the lighting pass draws.
type lightSprites struct {
	pole   *ebiten.Image    // Street lamp pool.
	lot    *ebiten.Image    // Car park lamp pool.
	tail   *ebiten.Image    // Red glow behind the car.
	window *ebiten.Image    // One lit window.
	bulb   *ebiten.Image    // A street lamp head, seen from above.
	post   *ebiten.Image    // A car park lamp's bulb.
	spark  *ebiten.Image    // The glow around one spark.
	flash  *ebiten.Image    // The burst of light at a collision.
	fire   *ebiten.Image    // The glow of a burning car.
	blast  *ebiten.Image    // The great flash of an explosion.
	muzzle *ebiten.Image    // The flash of a gunshot.
	siren  [2]*ebiten.Image // The red and the blue glow of a police car's lights.
	spill  *ebiten.Image    // Lamplight leaking out of a shop's door or window.
}

func newLightSprites() lightSprites {
	window := ebiten.NewImage(windowWidth, windowHeight)
	window.Fill(color.RGBA{R: 242, G: 188, B: 113, A: 255})
	post := ebiten.NewImage(2, 2)
	post.Fill(color.RGBA{R: 118, G: 222, B: 211, A: 255})
	return lightSprites{
		pole:   newGlow(poleReach, color.NRGBA{R: 255, G: 196, B: 110, A: 255}, 0.9),
		lot:    newGlow(lotLampReach, color.NRGBA{R: 118, G: 222, B: 211, A: 255}, 0.75),
		tail:   newGlow(tailReach, color.NRGBA{R: 255, G: 40, B: 44, A: 255}, 0.9),
		window: window,
		bulb:   newBulb(),
		post:   post,
		spark:  newGlow(9, color.NRGBA{R: 255, G: 170, B: 70, A: 255}, 0.7),
		flash:  newGlow(34, color.NRGBA{R: 255, G: 210, B: 140, A: 255}, 0.95),
		fire:   newGlow(44, color.NRGBA{R: 255, G: 140, B: 50, A: 255}, 0.85),
		blast:  newGlow(120, color.NRGBA{R: 255, G: 215, B: 150, A: 255}, 1),
		muzzle: newGlow(18, color.NRGBA{R: 255, G: 220, B: 150, A: 255}, 0.9),
		spill:  newGlow(doorGlowReach, color.NRGBA{R: 255, G: 190, B: 110, A: 255}, 0.8),
		siren: [2]*ebiten.Image{
			newGlow(40, color.NRGBA{R: 255, G: 40, B: 50, A: 255}, 0.8),
			newGlow(40, color.NRGBA{R: 50, G: 90, B: 255, A: 255}, 0.8),
		},
	}
}

// newBulb draws a street lamp head: a dim halo around a bright lens.
func newBulb() *ebiten.Image {
	bulb := ebiten.NewImage(bulbSize, bulbSize)
	fill(bulb, image.Rect(0, 0, bulbSize, bulbSize), color.RGBA{R: 150, G: 120, B: 70, A: 255})
	fill(bulb, image.Rect(1, 1, bulbSize-1, bulbSize-1), color.RGBA{R: 255, G: 230, B: 160, A: 255})
	return bulb
}

const bulbSize = 6

// ensureLightmap keeps the light map the size of the screen.
func (g *Game) ensureLightmap(w, h int) {
	if g.lightmap != nil && g.lightmap.Bounds().Dx() == w && g.lightmap.Bounds().Dy() == h {
		return
	}
	if g.lightmap != nil {
		g.lightmap.Deallocate()
	}
	g.lightmap = ebiten.NewImage(w, h)
}

// addLight adds a glow sprite, centred on a world point, to the light map.
func (g *Game) addLight(sprite *ebiten.Image, x, y float64, view ebiten.GeoM, power float64) {
	radius := float64(sprite.Bounds().Dx()) / 2
	opts := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear}
	opts.GeoM.Translate(x-radius, y-radius)
	opts.GeoM.Concat(view)
	opts.ColorScale.ScaleAlpha(float32(power))
	g.lightmap.DrawImage(sprite, &opts)
}

// drawLighting builds the light map for the sky and every lamp in view, then multiplies it into the scene.
func (g *Game) drawLighting(screen *ebiten.Image, car drive.Car, view ebiten.GeoM, camera cameraView, sky skyState) {
	bounds := screen.Bounds()
	g.ensureLightmap(bounds.Dx(), bounds.Dy())
	g.lightmap.Fill(color.RGBA{
		R: uint8(sky.ambient[0] * 255),
		G: uint8(sky.ambient[1] * 255),
		B: uint8(sky.ambient[2] * 255),
		A: 255,
	})

	if sky.lamps > 0.01 {
		for _, pole := range g.sim.City().Poles {
			if g.isWithin(car, float64(pole.Head.X), float64(pole.Head.Y), poleReach) {
				g.addLight(g.lights.pole, float64(pole.Head.X), float64(pole.Head.Y), view, sky.lamps)
			}
		}
		for _, lamp := range g.lotLamps {
			if g.isWithin(car, float64(lamp.X), float64(lamp.Y), lotLampReach) {
				g.addLight(g.lights.lot, float64(lamp.X), float64(lamp.Y), view, sky.lamps)
			}
		}
	}

	g.addInteriorSpill(view, camera.visible, sky)
	g.addBoothGlow(view, camera.visible, sky)
	g.drawVehicleLights(view, camera.visible, sky)
	g.drawSparkLights(view, camera.visible)
	g.drawFireLights(view, camera)
	g.drawSirenLights(view, camera.visible)

	isDriving := !g.sim.OnFoot()
	isRunning := g.sim.CarHealth() > 0 // A broken-down car's lights are dead too.
	if g.isHeadlightsOn && isDriving && isRunning {
		g.shapeBeam(car.X, car.Y, car.Angle)
		opts := carTransform(car.Angle, camera.zoom, camera.centerX, camera.centerY, carWidth/2, -float64(g.beamView.Bounds().Dy())/2)
		opts.Blend = ebiten.BlendLighter
		opts.Filter = ebiten.FilterLinear
		// Headlights barely register in daylight.
		opts.ColorScale.ScaleAlpha(float32(0.25 + 0.75*sky.lamps))
		g.lightmap.DrawImage(g.beamView, &opts)
	}
	if isDriving && isRunning && (g.isHeadlightsOn || car.IsBraking) {
		power := 0.45
		if car.IsBraking {
			power = 1
		}
		sin, cos := math.Sincos(car.Angle)
		const behind = carWidth/2 + 4
		g.addLight(g.lights.tail, car.X-behind*cos, car.Y-behind*sin, view, power*(0.4+0.6*sky.lamps))
	}

	screen.DrawRectShader(bounds.Dx(), bounds.Dy(), g.lightShader, &ebiten.DrawRectShaderOptions{
		Images: [4]*ebiten.Image{g.lightmap},
		Blend:  multiplyBlend,
		Uniforms: map[string]any{
			"Size":     []float32{float32(bounds.Dx()), float32(bounds.Dy())},
			"Vignette": float32(0.28 + 0.2*sky.lamps),
		},
	})
}

// drawEmissive adds the lit windows and car park lamp bulbs, which glow on top of the lit scene.
func (g *Game) drawEmissive(screen *ebiten.Image, car drive.Car, view ebiten.GeoM, camera cameraView, filter ebiten.Filter, sky skyState) {
	if sky.windows > 0.01 {
		for _, block := range g.sim.City().Blocks {
			for _, roof := range block.Buildings {
				if !roof.Overlaps(camera.visible) {
					continue
				}
				for x := roof.Min.X + 4; x < roof.Max.X-6; x += 8 {
					if !isWindowLit(x, roof.Max.Y) {
						continue
					}
					opts := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: filter}
					opts.GeoM.Translate(float64(x), float64(roof.Max.Y-5))
					opts.GeoM.Concat(view)
					opts.ColorScale.ScaleAlpha(float32(sky.windows))
					screen.DrawImage(g.lights.window, &opts)
				}
			}
		}
	}
	if sky.lamps > 0.01 {
		for _, lamp := range g.lotLamps {
			if !g.isWithin(car, float64(lamp.X), float64(lamp.Y), cullMargin) {
				continue
			}
			opts := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: filter}
			opts.GeoM.Translate(float64(lamp.X-1), float64(lamp.Y-1))
			opts.GeoM.Concat(view)
			opts.ColorScale.ScaleAlpha(float32(sky.lamps))
			screen.DrawImage(g.lights.post, &opts)
		}
	}
}

// isWindowLit leaves a few windows dark so a facade looks lived in; it depends only on position, so it never flickers.
func isWindowLit(x, y int) bool { return (x/8*31+y*17)%5 != 0 }
