package fatamorgana

import (
	"image"
)

const (
	foregroundValue uint8 = 255 // white
	backgroundValue uint8 = 0   // black
)

// BinaryImage is a 1-bit binary image.
type BinaryImage struct {
	data   *image.Gray
	format ImageType
}

// NewBinaryImage wraps img and returns a new [BinaryImage] struct.
func NewBinaryImage(img *image.Gray) (*BinaryImage, error) {
	if !isBinary(img) {
		return nil, ErrNotBinary
	}

	return &BinaryImage{data: img}, nil
}

func (b *BinaryImage) Data() *image.Gray {
	return b.data
}

// Format returns the image format name ("png", "jpeg" or "unknown").
func (b *BinaryImage) Format() string {
	return b.format.String()
}

// Bounds returns the image bounds.
func (b *BinaryImage) Bounds() image.Rectangle {
	return b.data.Bounds()
}

func (b *BinaryImage) Foreground(x, y int) bool {
	return b.data.GrayAt(x, y).Y == foregroundValue
}

// func (b *BinaryImage) Image() *Image {
// 	return &Image{data: b.data, format: b.format}
// }

// Inverse swaps foreground and background.
func (b *BinaryImage) Inverse() *BinaryImage {
	bounds := b.data.Bounds()
	w := bounds.Dx()
	out := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		src := b.data.Pix[b.data.PixOffset(bounds.Min.X, y):][:w]
		dst := out.Pix[out.PixOffset(bounds.Min.X, y):][:w]
		for i, v := range src {
			dst[i] = ^v
		}
	}

	return &BinaryImage{out, b.format}
}

func (b *BinaryImage) Bytes() ([]byte, error) {
	return encode(b.format, b.data)
}

func (b *BinaryImage) Base64() (string, error) {
	return encodeBase64(b.format, b.data)
}

func (b *BinaryImage) Save(path, filename string) error {
	ext := "." + b.format.String()
	return write(b.data, b.format, path, filename+ext)
}

// isBinary reports whether every pixel of img is 0 or 255.
func isBinary(img *image.Gray) bool {
	b := img.Bounds()
	w := b.Dx()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for _, v := range img.Pix[img.PixOffset(b.Min.X, y):][:w] {
			if v != foregroundValue && v != backgroundValue {
				return false
			}
		}
	}

	return true
}
