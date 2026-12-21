package fatamorgana

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/mushoffa/fatamorgana/grayscale"
	"github.com/mushoffa/fatamorgana/threshold"
)

// Image is a data struct which embeds Go standard image library.
type Image struct {
	data   image.Image
	format ImageType
}

// NewImage returns a new [Image] struct.
func NewImage(img image.Image) *Image {

	return &Image{data: img}
}

func NewImageWithExtension(img image.Image, ext string) *Image {
	format := formatType(ext)

	return &Image{
		data:   img,
		format: format,
	}
}

func (p *Image) Data() image.Image {
	return p.data
}

// Format returns the image format name ("png", "jpeg", "tiff" or "unknown").
func (p *Image) Format() string {
	return p.format.String()
}

func (p *Image) MimeType() string {
	mimeEncoding := "data:image/%s;base64,"

	switch p.format.String() {
	case "png":
		return fmt.Sprintf(mimeEncoding, "png")
	case "jpeg":
		return fmt.Sprintf(mimeEncoding, "jpeg")
	case "tiff":
		return fmt.Sprintf(mimeEncoding, "tiff")
	default:
		return ""
	}
}

// IsRGB reports whether the image uses a color model from the RGB family:
// RGBA, NRGBA, their 16-bit variants, or YCbCr (the model of color JPEG files).
//
// It looks at the image's color model, not at its pixels. Paletted and other
// custom models are neither IsGray nor IsRGB. A nil image is not RGB.
func (p *Image) IsRGB() bool {
	if p == nil || p.data == nil {
		return false
	}

	switch p.data.ColorModel() {
	case color.RGBAModel, color.NRGBAModel, color.RGBA64Model, color.NRGBA64Model, color.YCbCrModel:
		return true
	}

	return false
}

// IsGray reports whether the image uses a grayscale color model (8-bit or
// 16-bit gray), such as the *image.Gray values the standard decoders return
// for grayscale PNG and JPEG files.
//
// It looks at the image's color model, not at its pixels:
// a color image whose pixels all happen to have equal red, green and blue values is not reported as gray.
// A nil image is not gray.
func (p *Image) IsGray() bool {
	if p == nil || p.data == nil {
		return false
	}

	switch p.data.ColorModel() {
	case color.GrayModel, color.Gray16Model:
		return true
	}

	return false
}

// IsBinary reports whether the image is an 8-bit grayscale image whose pixels
// are all 0 (black) or 255 (white), so it can be wrapped by NewBinaryImage.
// Unlike IsGray and IsRGB this scans every pixel, so it costs one pass over
// the image. Images that are not 8-bit gray, including 16-bit gray and color
// images that happen to contain only black and white, are not reported as
// binary; convert them with Grayscale and Threshold first.
// A nil image is not binary.
func (p *Image) IsBinary() bool {
	if p == nil {
		return false
	}

	gray, ok := p.data.(*image.Gray)
	if !ok || gray == nil {
		return false
	}

	return isBinary(gray)
}

// HeatMap returns a false-color copy of the image, read directly from its RGB
// values without converting to grayscale. A pixel's intensity is its largest
// channel, max(R, G, B) (the V of HSV), shown as a color: blue (lowest), cyan,
// green, yellow, then red (highest).
//
// The result has the same bounds and format as the source and is fully opaque.
func (p *Image) HeatMap(palette HeatMapPalette) *Image {
	bounds := p.data.Bounds()
	heat := image.NewRGBA(bounds)
	colors := palette.colors()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := p.data.At(x, y).RGBA()
			heat.SetRGBA(x, y, colors[max(r, g, b)>>8])
		}
	}

	return &Image{data: heat, format: p.format}
}

// Binary converts Image to [GrayImage]
func (p *Image) Grayscale(method grayscale.Method) (*GrayImage, error) {
	gray, err := grayscale.Convert(p.Data(), method)
	if err != nil {
		return nil, err
	}

	return &GrayImage{gray, p.format}, nil
}

// Binary converts Image to [BinaryImage]
func (p *Image) Binary(method grayscale.Method, alg threshold.Algorithm) (*BinaryImage, error) {
	gray, err := p.Grayscale(method)
	if err != nil {
		return nil, err
	}
	return gray.Binary(alg)
}

// Naive binary conversion, only work in case of the image is alread in binary
// but in 24-bit color space
func (p *Image) FastBinary() *BinaryImage {
	b := p.data.Bounds()
	out := image.NewGray(b)
	draw.Draw(out, b, p.data, b.Min, draw.Src)

	return &BinaryImage{out, p.format}
}

func (p *Image) Bytes() ([]byte, error) {
	return encode(p.format, p.data)
}

func (p *Image) Base64() (string, error) {
	return encodeBase64(p.format, p.data)
}

func (p *Image) Save(path, filename string) error {
	ext := "." + p.format.String()
	return write(p.data, p.format, path, filename+ext)
}
