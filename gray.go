package fatamorgana

import (
	"image"

	"github.com/mushoffa/fatamorgana/threshold"
)

// GrayImage is an 8-bit grayscale image.
type GrayImage struct {
	data   *image.Gray
	format ImageType
}

// NewGrayImage wraps img and returns a new [GrayImage] struct.
func NewGrayImage(img *image.Gray) *GrayImage {
	return &GrayImage{data: img}
}

func (g *GrayImage) Data() *image.Gray {
	return g.data
}

// Format returns the image format name ("png", "jpeg" or "unknown").
func (g *GrayImage) Format() string {
	return g.format.String()
}

// func (g *GrayImage) Image() *Image {
// 	return &Image{data: g.data, format: g.format}
// }

// Inverse returns the negative of the image (every pixel v becomes 255-v).
func (g *GrayImage) Inverse() *GrayImage {
	b := g.data.Bounds()
	w := b.Dx()
	out := image.NewGray(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		src := g.data.Pix[g.data.PixOffset(b.Min.X, y):][:w]
		dst := out.Pix[out.PixOffset(b.Min.X, y):][:w]
		for i, v := range src {
			dst[i] = ^v
		}
	}

	return &GrayImage{out, g.format}
}

// HeatMap returns a false-color copy of the grayscale image: blue (black),
// cyan, green, yellow, then red (white).
//
// The result has the same bounds and format as the source and is fully opaque.
func (g *GrayImage) HeatMap(palette HeatMapPalette) *Image {
	bounds := g.data.Bounds()
	heat := image.NewRGBA(bounds)
	colors := palette.colors()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			heat.SetRGBA(x, y, colors[g.data.GrayAt(x, y).Y])
		}
	}

	return &Image{data: heat, format: g.format}
}

// Binary converts the grayscale image to a binary image with the given
// threshold algorithm.
//
// For example:
// threshold.GlobalOtsu{} for a global Otsu.
// threshold or threshold.SauvolaOptions{} for adaptive Sauvola thresholding.
//
// A pixel greater than its threshold becomes foreground (white).
// A nil algorithm selects Otsu as default.
func (g *GrayImage) Binary(alg threshold.Algorithm) (*BinaryImage, error) {
	if alg == nil {
		alg = threshold.GlobalOtsu{}
	}

	at, err := alg.Compute(g.data)
	if err != nil {
		return nil, err
	}

	b := g.data.Bounds()
	w := b.Dx()
	out := image.NewGray(b)

	for y := 0; y < b.Dy(); y++ {
		src := g.data.Pix[g.data.PixOffset(b.Min.X, b.Min.Y+y):][:w]
		dst := out.Pix[out.PixOffset(b.Min.X, b.Min.Y+y):][:w]
		for x, v := range src {
			if v > at(x, y) {
				dst[x] = foregroundValue
			}
		}
	}

	return &BinaryImage{out, g.format}, nil
}

func (g *GrayImage) Bytes() ([]byte, error) {
	return encode(g.format, g.data)
}

func (g *GrayImage) Base64() (string, error) {
	return encodeBase64(g.format, g.data)
}

func (g *GrayImage) Save(path, filename string) error {
	ext := "." + g.format.String()
	return write(g.data, g.format, path, filename+ext)
}
