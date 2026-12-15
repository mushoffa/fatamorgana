package fatamorgana

import (
	"image"

	"github.com/mushoffa/fatamorgana/binarization"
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

// OtsuBinary converts grayscale image to binary image using global Otsu method
func (g *GrayImage) OtsuBinary() *BinaryImage {
	t, err := threshold.Otsu(g.data)
	if err != nil {
		return nil
	}

	binary, _ := binarization.Otsu(g.data, t)
	return &BinaryImage{binary, g.format}
}

func (g *GrayImage) Bytes() ([]byte, error) {
	return encode(g.format, g.data)
}

func (g *GrayImage) Base64() (string, error) {
	return encodeBase64(g.format, g.data)
}
