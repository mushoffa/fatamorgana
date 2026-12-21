package threshold

import (
	"errors"
	"image"
	"math"
)

// Default Sauvola parameters.
const (
	// DefaultSauvolaWindow is the default side length (in pixels) of the square local window.
	DefaultSauvolaWindow = 15

	// DefaultSauvolaK is the default sensitivity.
	// Sauvola and Pietikäinen suggest 0.5; 0.2–0.34 is common for document images.
	DefaultSauvolaK = 0.34

	// DefaultSauvolaR is the default dynamic range of the standard deviation for an 8-bit image.
	DefaultSauvolaR = 128.0
)

// ErrInvalidWindow is returned when the window size is not a positive odd number.
var ErrInvalidWindow = errors.New("threshold: window size must be a positive odd number")

// SauvolaOptions configures Sauvola. Zero values select the defaults.
type SauvolaOptions struct {
	// Window is the side length of the square neighborhood. It must be odd.
	// Zero means DefaultSauvolaWindow.
	Window int

	// K controls how strongly the local standard deviation lowers the threshold below the local mean.
	// Zero means DefaultSauvolaK.
	K float64

	// R is the dynamic range of the standard deviation.
	// Zero means DefaultSauvolaR.
	R float64
}

// Compute implements Algorithm,
// so SauvolaOptions can be passed wherever a Algorithm is expected.
// Zero values select the defaults, as in Sauvola.
func (o SauvolaOptions) Compute(img *image.Gray) (PixelMap, error) {
	thresholds, err := Sauvola(img, o)
	if err != nil {
		return nil, err
	}

	return func(x, y int) uint8 { return thresholds[y][x] }, nil
}

// Sauvola computes a per-pixel adaptive threshold map using Sauvola's method:
//
//	T(x, y) = m(x, y) * (1 + K * (s(x, y)/R - 1))
//
// where m and s are the mean and standard deviation of the gray values in a
// Window×Window neighborhood centered on (x, y). The neighborhood is clipped
// at the image borders, so edge pixels use a smaller window.
//
// The result is indexed [y][x] relative to the image's top-left corner
// (img.Bounds().Min), so it is correct for sub-images too. A pixel is
// considered foreground (white) when its value is greater than its threshold,
// matching the convention of Otsu and Image.Monochrome.
//
// Runtime is O(width*height) regardless of the window size.
func Sauvola(img *image.Gray, opt SauvolaOptions) ([][]uint8, error) {
	if img == nil || img.Bounds().Empty() {
		return nil, ErrEmptyImage
	}
	if opt.Window == 0 {
		opt.Window = DefaultSauvolaWindow
	}
	if opt.K == 0 {
		opt.K = DefaultSauvolaK
	}
	if opt.R == 0 {
		opt.R = DefaultSauvolaR
	}
	if opt.Window < 1 || opt.Window%2 == 0 {
		return nil, ErrInvalidWindow
	}

	b := img.Bounds()
	out := newThresholdMap(b.Dx(), b.Dy())

	forEachWindow(img, opt.Window, func(x, y, n int, sum, sqSum int64) {
		mean := float64(sum) / float64(n)
		variance := float64(sqSum)/float64(n) - mean*mean
		if variance < 0 {
			variance = 0 // guard against rounding error
		}
		std := math.Sqrt(variance)

		t := mean * (1 + opt.K*(std/opt.R-1))
		out[y][x] = clampUint8(t)
	})

	return out, nil
}
