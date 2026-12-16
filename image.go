package fatamorgana

import (
	"fmt"
	"image"
	"image/color"
	"sync"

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

func (p *Image) Format() string {
	return p.format.String()
}

func (p *Image) MimeType() string {
	mimeEncoding := "data:image/%s;base64,"

	switch p.format.String() {
	case "png":
		return fmt.Sprintf(mimeEncoding, "png")
	case "jpg":
		return fmt.Sprintf(mimeEncoding, "jpeg")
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

func (p *Image) Grayscale(method grayscale.MethodType) *GrayImage {
	var wg sync.WaitGroup

	bounds := p.data.Bounds()
	gray := image.NewGray(bounds)

	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		wg.Add(1)
		go func(x int, wg *sync.WaitGroup, g *image.Gray) {
			defer wg.Done()

			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				pixel := p.data.At(x, y)
				c := method.Convert(pixel)
				g.Set(x, y, c)
			}
		}(x, &wg, gray)
	}

	wg.Wait()

	return &GrayImage{gray, p.format}
}

// Binary converts Image to binary image
// currently using Otsu as default threshold method
func (p *Image) Binary(method grayscale.MethodType, alg threshold.Algorithm) (*BinaryImage, error) {
	return p.Grayscale(method).Binary(alg)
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
