package grayscale

// perceptual

func luma601(r, g, b uint8) uint8 {
	return round8(0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b))
}

func luma709(r, g, b uint8) uint8 {
	return round8(0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b))
}

func luma2020(r, g, b uint8) uint8 {
	return round8(0.2627*float64(r) + 0.6780*float64(g) + 0.0593*float64(b))
}

func luma2100(r, g, b uint8) uint8 {
	return round8(0.2627*float64(r) + 0.6780*float64(g) + 0.0593*float64(b))
}

func lumaSMPTE240M(r, g, b uint8) uint8 {
	return round8(0.212*float64(r) + 0.701*float64(g) + 0.087*float64(b))
}

func luma601Int(r, g, b uint8) uint8 {
	return uint8((77*uint32(r) + 150*uint32(g) + 29*uint32(b)) >> 8)
}

func luma709Int(r, g, b uint8) uint8 {
	return uint8((54*uint32(r) + 183*uint32(g) + 19*uint32(b)) >> 8)
}

func ycocg(r, g, b uint8) uint8 {
	return uint8((uint32(r) + 2*uint32(g) + uint32(b)) >> 2)
}
