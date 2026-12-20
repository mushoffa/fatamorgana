package grayscale

import (
	"math"
)

// non-perceptual & lightness

func luminanceLinear709(r, g, b uint8) uint8 {
	return round8(linearToSRGB(linearY(r, g, b)) * 255)
}

func averageLinear(r, g, b uint8) uint8 {
	return round8(linearToSRGB((toLinear[r]+toLinear[g]+toLinear[b])/3) * 255)
}

func cielStar(r, g, b uint8) uint8 {
	return round8(cielStarChannel(linearY(r, g, b)) / 100 * 255)
}

// cielStarChannel converts relative luminance Y (0..1) to CIE L* (0..100).
func cielStarChannel(y float64) float64 {
	const (
		epsilon = 216.0 / 24389.0
		kappa   = 24389.0 / 27.0
	)
	if y > epsilon {
		return 116*math.Cbrt(y) - 16
	}
	return kappa * y
}

func okLab(r, g, b uint8) uint8 {
	return round8(oklabL(r, g, b) * 255)
}

// oklabL returns the Oklab lightness (0..1) of an sRGB pixel.
func oklabL(r, g, b uint8) float64 {
	lr, lg, lb := toLinear[r], toLinear[g], toLinear[b]
	l := math.Cbrt(0.4122214708*lr + 0.5363325363*lg + 0.0514459929*lb)
	m := math.Cbrt(0.2119034982*lr + 0.6806995451*lg + 0.1073969566*lb)
	s := math.Cbrt(0.0883024619*lr + 0.2817188376*lg + 0.6299787005*lb)
	return 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
}

// linearY is relative luminance (Luma. 709 primaries) of an sRGB pixel.
func linearY(r, g, b uint8) float64 {
	return 0.2126*toLinear[r] + 0.7152*toLinear[g] + 0.0722*toLinear[b]
}
