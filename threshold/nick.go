package threshold

import (
	"image"
	"math"
)

// Default NICK parameters.
const (
	// DefaultNICKWindow is the default side length (in pixels) of the square
	// local window. Khurshid et al. used 19. The window should be wider than the
	// thickest stroke, otherwise the middle of that stroke is lost.
	DefaultNICKWindow = 25

	// DefaultNICKK is the default NICK factor. Khurshid et al. give a range of
	// -0.2 to -0.1: values near -0.2 remove almost all noise but can break or
	// lose faint characters, values near -0.1 keep text crisp and unbroken but
	// leave some noise.
	DefaultNICKK = -0.1
)

// NICKOptions configures NICK. Zero values select the defaults.
type NICKOptions struct {
	// Window is the side length of the square neighborhood. It must be odd.
	// Zero means DefaultNICKWindow.
	Window int
	// K is the NICK factor, normally in [-0.2, -0.1]. Zero means DefaultNICKK
	// (a threshold equal to the local mean is not useful, so zero is reserved
	// for "unset").
	K float64
}

// Compute implements Algorithm, so NICKOptions can be passed wherever an
// Algorithm is expected. Zero values select the defaults, as in NICK.
func (o NICKOptions) Compute(img *image.Gray) (PixelMap, error) {
	thresholds, err := NICK(img, o)
	if err != nil {
		return nil, err
	}

	return func(x, y int) uint8 { return thresholds[y][x] }, nil
}

// NICK computes a per-pixel adaptive threshold map using the NICK method of
// Khurshid et al. (2009), designed for degraded documents such as stained
// historical manuscripts:
//
//	T(x, y) = m(x, y) + K * sqrt((Σp² - m²) / NP)
//
// where m is the mean of the gray values in a Window×Window neighborhood
// centered on (x, y), Σp² is the sum of their squares, and NP is the number of
// pixels in the neighborhood.
//
// Note that this is not Niblack's standard deviation: m² is subtracted once,
// not NP times, so the square root is close to the root mean square of the
// window, and T is close to (1+K)*m whatever the local contrast. With the
// default K of -0.1, a pixel is therefore ink only when it is about 10% or more
// darker than its neighborhood mean. This keeps blank paper white, but loses
// fainter ink. A K nearer zero recovers it at the cost of more background noise.
//
// The neighborhood is clipped at the image borders, so edge pixels use a
// smaller window. The result is indexed [y][x] relative to the image's
// top-left corner (img.Bounds().Min), so it is correct for sub-images too. A
// pixel is considered foreground (white) when its value is greater than its
// threshold, matching the convention of Otsu, Sauvola and Image.Monochrome.
//
// Runtime is O(width*height) regardless of the window size.
func NICK(img *image.Gray, opt NICKOptions) ([][]uint8, error) {
	if img == nil || img.Bounds().Empty() {
		return nil, ErrEmptyImage
	}
	if opt.Window == 0 {
		opt.Window = DefaultNICKWindow
	}
	if opt.K == 0 {
		opt.K = DefaultNICKK
	}
	if opt.Window < 1 || opt.Window%2 == 0 {
		return nil, ErrInvalidWindow
	}

	b := img.Bounds()
	out := newThresholdMap(b.Dx(), b.Dy())

	forEachWindow(img, opt.Window, func(x, y, n int, sum, sqSum int64) {
		mean := float64(sum) / float64(n)
		// Never negative: the sum of squares is at least mean².
		spread := math.Sqrt((float64(sqSum) - mean*mean) / float64(n))

		out[y][x] = clampUint8(mean + opt.K*spread)
	})

	return out, nil
}
