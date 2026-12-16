package fatamorgana

import "image/color"

// HeatMapPalette selects the colors of a heat map.
type HeatMapPalette int

// Available heat map palettes. Each comment lists the colors from the lowest
// intensity to the highest.
const (
	// PaletteRainbow: blue, cyan, green, yellow, red.
	PaletteRainbow HeatMapPalette = iota
	// PaletteInferno: black, purple, orange, pale yellow.
	PaletteInferno
	// PaletteMagma: black, purple, pink, cream.
	PaletteMagma
	// PaletteViridis: purple, teal, green, yellow.
	PaletteViridis
	// PaletteCividis: navy, gray, yellow.
	PaletteCividis
	// PaletteRdBu: blue, white, red (diverging).
	PaletteRdBu
)

// paletteStops holds each palette's colors, evenly spaced over the intensity
// range. Inferno, Magma, Viridis and Cividis are sampled from the matplotlib
// colormaps of the same names; RdBu is the ColorBrewer map, reversed so that
// high intensities are red.
var paletteStops = [...][]color.RGBA{
	// blue, cyan, green, yellow, red
	PaletteRainbow: {
		{R: 0, G: 0, B: 255, A: 255},
		{R: 0, G: 255, B: 255, A: 255},
		{R: 0, G: 255, B: 0, A: 255},
		{R: 255, G: 255, B: 0, A: 255},
		{R: 255, G: 0, B: 0, A: 255},
	},
	// black, purple, orange, pale yellow
	PaletteInferno: {
		{R: 0, G: 0, B: 4, A: 255},
		{R: 4, G: 3, B: 18, A: 255},
		{R: 11, G: 7, B: 36, A: 255},
		{R: 21, G: 11, B: 55, A: 255},
		{R: 33, G: 12, B: 74, A: 255},
		{R: 47, G: 10, B: 91, A: 255},
		{R: 61, G: 9, B: 101, A: 255},
		{R: 74, G: 12, B: 107, A: 255},
		{R: 87, G: 16, B: 110, A: 255},
		{R: 100, G: 21, B: 110, A: 255},
		{R: 113, G: 25, B: 110, A: 255},
		{R: 125, G: 30, B: 109, A: 255},
		{R: 138, G: 34, B: 106, A: 255},
		{R: 151, G: 39, B: 102, A: 255},
		{R: 163, G: 44, B: 97, A: 255},
		{R: 176, G: 49, B: 91, A: 255},
		{R: 188, G: 55, B: 84, A: 255},
		{R: 199, G: 62, B: 76, A: 255},
		{R: 210, G: 70, B: 68, A: 255},
		{R: 219, G: 80, B: 59, A: 255},
		{R: 228, G: 90, B: 49, A: 255},
		{R: 235, G: 102, B: 40, A: 255},
		{R: 241, G: 115, B: 29, A: 255},
		{R: 246, G: 128, B: 19, A: 255},
		{R: 249, G: 142, B: 9, A: 255},
		{R: 251, G: 157, B: 7, A: 255},
		{R: 252, G: 172, B: 17, A: 255},
		{R: 251, G: 188, B: 33, A: 255},
		{R: 249, G: 203, B: 53, A: 255},
		{R: 245, G: 219, B: 76, A: 255},
		{R: 242, G: 234, B: 105, A: 255},
		{R: 243, G: 246, B: 138, A: 255},
		{R: 252, G: 255, B: 164, A: 255},
	},
	// black, purple, pink, cream
	PaletteMagma: {
		{R: 0, G: 0, B: 4, A: 255},
		{R: 3, G: 3, B: 18, A: 255},
		{R: 10, G: 8, B: 34, A: 255},
		{R: 19, G: 13, B: 52, A: 255},
		{R: 29, G: 17, B: 71, A: 255},
		{R: 41, G: 17, B: 90, A: 255},
		{R: 54, G: 16, B: 107, A: 255},
		{R: 68, G: 15, B: 118, A: 255},
		{R: 81, G: 18, B: 124, A: 255},
		{R: 93, G: 23, B: 127, A: 255},
		{R: 106, G: 28, B: 129, A: 255},
		{R: 118, G: 33, B: 129, A: 255},
		{R: 131, G: 38, B: 129, A: 255},
		{R: 144, G: 42, B: 129, A: 255},
		{R: 156, G: 46, B: 127, A: 255},
		{R: 170, G: 51, B: 125, A: 255},
		{R: 183, G: 55, B: 121, A: 255},
		{R: 196, G: 60, B: 117, A: 255},
		{R: 208, G: 65, B: 111, A: 255},
		{R: 220, G: 72, B: 105, A: 255},
		{R: 231, G: 82, B: 99, A: 255},
		{R: 239, G: 93, B: 94, A: 255},
		{R: 245, G: 107, B: 92, A: 255},
		{R: 249, G: 121, B: 93, A: 255},
		{R: 252, G: 137, B: 97, A: 255},
		{R: 253, G: 152, B: 105, A: 255},
		{R: 254, G: 167, B: 114, A: 255},
		{R: 254, G: 182, B: 124, A: 255},
		{R: 254, G: 196, B: 136, A: 255},
		{R: 254, G: 211, B: 149, A: 255},
		{R: 253, G: 226, B: 163, A: 255},
		{R: 252, G: 240, B: 178, A: 255},
		{R: 252, G: 253, B: 191, A: 255},
	},
	// purple, teal, green, yellow
	PaletteViridis: {
		{R: 68, G: 1, B: 84, A: 255},
		{R: 71, G: 13, B: 96, A: 255},
		{R: 72, G: 24, B: 106, A: 255},
		{R: 72, G: 35, B: 116, A: 255},
		{R: 71, G: 45, B: 123, A: 255},
		{R: 69, G: 55, B: 129, A: 255},
		{R: 66, G: 64, B: 134, A: 255},
		{R: 62, G: 73, B: 137, A: 255},
		{R: 59, G: 82, B: 139, A: 255},
		{R: 55, G: 91, B: 141, A: 255},
		{R: 51, G: 99, B: 141, A: 255},
		{R: 47, G: 107, B: 142, A: 255},
		{R: 44, G: 114, B: 142, A: 255},
		{R: 41, G: 122, B: 142, A: 255},
		{R: 38, G: 130, B: 142, A: 255},
		{R: 35, G: 137, B: 142, A: 255},
		{R: 33, G: 145, B: 140, A: 255},
		{R: 31, G: 152, B: 139, A: 255},
		{R: 31, G: 160, B: 136, A: 255},
		{R: 34, G: 167, B: 133, A: 255},
		{R: 40, G: 174, B: 128, A: 255},
		{R: 50, G: 182, B: 122, A: 255},
		{R: 63, G: 188, B: 115, A: 255},
		{R: 78, G: 195, B: 107, A: 255},
		{R: 94, G: 201, B: 98, A: 255},
		{R: 112, G: 207, B: 87, A: 255},
		{R: 132, G: 212, B: 75, A: 255},
		{R: 152, G: 216, B: 62, A: 255},
		{R: 173, G: 220, B: 48, A: 255},
		{R: 194, G: 223, B: 35, A: 255},
		{R: 216, G: 226, B: 25, A: 255},
		{R: 236, G: 229, B: 27, A: 255},
		{R: 253, G: 231, B: 37, A: 255},
	},
	// navy, gray, yellow
	PaletteCividis: {
		{R: 0, G: 34, B: 78, A: 255},
		{R: 0, G: 40, B: 91, A: 255},
		{R: 0, G: 46, B: 106, A: 255},
		{R: 5, G: 51, B: 113, A: 255},
		{R: 26, G: 56, B: 111, A: 255},
		{R: 39, G: 62, B: 110, A: 255},
		{R: 50, G: 67, B: 109, A: 255},
		{R: 59, G: 73, B: 108, A: 255},
		{R: 67, G: 78, B: 108, A: 255},
		{R: 75, G: 84, B: 108, A: 255},
		{R: 83, G: 90, B: 109, A: 255},
		{R: 90, G: 95, B: 110, A: 255},
		{R: 97, G: 101, B: 111, A: 255},
		{R: 104, G: 106, B: 113, A: 255},
		{R: 111, G: 112, B: 115, A: 255},
		{R: 118, G: 118, B: 118, A: 255},
		{R: 125, G: 124, B: 120, A: 255},
		{R: 132, G: 130, B: 121, A: 255},
		{R: 140, G: 136, B: 120, A: 255},
		{R: 147, G: 142, B: 120, A: 255},
		{R: 155, G: 148, B: 118, A: 255},
		{R: 163, G: 154, B: 116, A: 255},
		{R: 171, G: 160, B: 114, A: 255},
		{R: 180, G: 167, B: 111, A: 255},
		{R: 188, G: 174, B: 108, A: 255},
		{R: 196, G: 180, B: 104, A: 255},
		{R: 205, G: 187, B: 99, A: 255},
		{R: 213, G: 194, B: 94, A: 255},
		{R: 222, G: 201, B: 88, A: 255},
		{R: 231, G: 209, B: 80, A: 255},
		{R: 240, G: 216, B: 70, A: 255},
		{R: 249, G: 224, B: 58, A: 255},
		{R: 254, G: 232, B: 56, A: 255},
	},
	// blue, white, red (diverging)
	PaletteRdBu: {
		{R: 5, G: 48, B: 97, A: 255},
		{R: 32, G: 101, B: 171, A: 255},
		{R: 67, G: 147, B: 195, A: 255},
		{R: 144, G: 196, B: 221, A: 255},
		{R: 209, G: 229, B: 240, A: 255},
		{R: 247, G: 246, B: 246, A: 255},
		{R: 253, G: 219, B: 199, A: 255},
		{R: 243, G: 164, B: 129, A: 255},
		{R: 214, G: 96, B: 77, A: 255},
		{R: 177, G: 24, B: 43, A: 255},
		{R: 103, G: 0, B: 31, A: 255},
	},
}

// colors returns the palette's color for every 8-bit intensity.
// A value that is not a known palette is treated as PaletteRainbow.
func (p HeatMapPalette) colors() (colors [256]color.RGBA) {
	if p < 0 || int(p) >= len(paletteStops) {
		p = PaletteRainbow
	}

	for i := range colors {
		colors[i] = interpolate(paletteStops[p], uint8(i))
	}

	return colors
}

// interpolate maps an intensity onto evenly spaced color stops by linear
// interpolation between the two neighboring stops.
func interpolate(stops []color.RGBA, v uint8) color.RGBA {
	segments := len(stops) - 1

	// pos/255 is the segment index and pos%255 the position within it.
	pos := int(v) * segments
	i := min(pos/255, segments-1)
	t := pos - i*255

	lerp := func(a, b uint8) uint8 {
		return uint8((int(a)*(255-t) + int(b)*t) / 255)
	}
	from, to := stops[i], stops[i+1]

	return color.RGBA{
		R: lerp(from.R, to.R),
		G: lerp(from.G, to.G),
		B: lerp(from.B, to.B),
		A: 255,
	}
}

// heatPalette returns the heat map color of every 8-bit intensity.
func heatPalette() (palette [256]color.RGBA) {
	for i := range palette {
		palette[i] = heatColor(uint8(i))
	}

	return palette
}

// heatColor maps an intensity to the blue-cyan-green-yellow-red gradient by
// linear interpolation between neighboring stops.
func heatColor(v uint8) color.RGBA {
	stops := [...]color.RGBA{
		{B: 255, A: 255},         // blue
		{G: 255, B: 255, A: 255}, // cyan
		{G: 255, A: 255},         // green
		{R: 255, G: 255, A: 255}, // yellow
		{R: 255, A: 255},         // red
	}
	const segments = len(stops) - 1

	// pos/255 is the segment index and pos%255 the position within it.
	pos := int(v) * segments
	i := min(pos/255, segments-1)
	t := pos - i*255

	lerp := func(a, b uint8) uint8 {
		return uint8((int(a)*(255-t) + int(b)*t) / 255)
	}
	from, to := stops[i], stops[i+1]

	return color.RGBA{
		R: lerp(from.R, to.R),
		G: lerp(from.G, to.G),
		B: lerp(from.B, to.B),
		A: 255,
	}
}
