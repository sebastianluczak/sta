package game

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
)

const (
	// carLampSlots must match the length of the Lamps array in car.kage.
	carLampSlots = 4
	// poleReach is how far, in world pixels, a street lamp lights the car and the road.
	poleReach = 56
)

//go:embed car.kage
var carShaderSource []byte

func newCarShader() (*ebiten.Shader, error) {
	shader, err := ebiten.NewShader(carShaderSource)
	if err != nil {
		return nil, fmt.Errorf("compile car shader: %w", err)
	}
	return shader, nil
}

// carLampUniform places the street lamps nearest the car in the car's own pixel space, as car.kage expects.
func carLampUniform(city drive.City, car drive.Car) []float32 {
	lamps := make([]float32, 4*carLampSlots)
	sin, cos := math.Sincos(-car.Angle)
	for i, pole := range city.PolesNear(car.X, car.Y, poleReach, carLampSlots) {
		dx, dy := float64(pole.Head.X)-car.X, float64(pole.Head.Y)-car.Y
		copy(lamps[4*i:], []float32{
			float32(dx*cos - dy*sin),
			float32(dx*sin + dy*cos),
			poleReach,
			1,
		})
	}
	return lamps
}
