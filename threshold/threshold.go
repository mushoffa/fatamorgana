package threshold

import (
	"image"
)

// PixelMap returns the threshold for the pixel at (x, y).
// Coordinates are counted from the image's top-left corner (img.Bounds().Min),
// so they work for sub-images too.
type PixelMap func(x, y int) uint8

// Algorithm is a binarization threshold algorithm. It chooses the threshold of every
// pixel of a grayscale image; a pixel is foreground (white) when its value is
// greater than its threshold.
//
// GlobalOtsu is an Otsu global method, and SauvolaOptions is a local (adaptive) one.
// Other methods, such as Niblack or Wolf, can be added by implementing this
// interface.
type Algorithm interface {
	Compute(img *image.Gray) (PixelMap, error)
}

// GlobalOtsu selects one global threshold for the whole image with Otsu's method.
type GlobalOtsu struct{}

// Compute implements Algorithm.
func (GlobalOtsu) Compute(img *image.Gray) (PixelMap, error) {
	t, err := Otsu(img)
	if err != nil {
		return nil, err
	}

	return func(x, y int) uint8 { return t }, nil
}
