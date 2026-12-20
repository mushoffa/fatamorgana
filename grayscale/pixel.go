package grayscale

import (
	"math"
)

// Pixel based methods
func average(r, g, b uint8) uint8 {
	return uint8((uint16(r) + uint16(g) + uint16(b) + 1) / 3)
}

func decompositionMax(r, g, b uint8) uint8 { return max(r, g, b) }
func decompositionMin(r, g, b uint8) uint8 { return min(r, g, b) }

func lightness(r, g, b uint8) uint8 {
	return uint8((uint16(decompositionMax(r, g, b)) + uint16(decompositionMin(r, g, b)) + 1) / 2)
}

func singleChannelRed(r, _, _ uint8) uint8   { return r }
func singleChannelGreen(_, g, _ uint8) uint8 { return g }
func singleChannelBlue(_, _, b uint8) uint8  { return b }

func rms(r, g, b uint8) uint8 {
	fr, fg, fb := float64(r), float64(g), float64(b)
	return round8(math.Sqrt((fr*fr + fg*fg + fb*fb) / 3))
}

// round8 rounds v (in 0..255 units) to the nearest uint8.
func round8(v float64) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return uint8(v + 0.5)
}
