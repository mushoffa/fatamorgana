package grayscale

import (
	"fmt"
	"image"
	"image/draw"
	"math"
)

// Method identifies a grayscale conversion algorithm.
type Method int

// PixelGrayscaler maps an 8-bit sRGB pixel to an 8-bit gray value.
type PixelGrayscaler func(r, g, b uint8) uint8

const (
	// Average is (R+G+B)/3 on the encoded values (also known as "gleam").
	Average Method = iota
	// DecompositionMax is max(R,G,B), the HSV value.
	DecompositionMax
	// DecompositionMin is min(R,G,B).
	DecompositionMin
	// Lightness is (max+min)/2, the HSL lightness or mid-range.
	Lightness
	// SingleChannelRed uses only the red channel.
	SingleChannelRed
	// SingleChannelGreen uses only the green channel.
	SingleChannelGreen
	// SingleChannelBlue uses only the blue channel.
	SingleChannelBlue
	// RMS is sqrt((R²+G²+B²)/3).
	RMS

	// Luma601 is luma with the ITU-R BT.601 weights (NTSC, JPEG, OpenCV, PIL).
	Luma601
	// Luma709 is luma with the ITU-R BT.709 weights (HDTV, sRGB primaries).
	Luma709
	// Luma2020 is luma with the ITU-R BT.2020 weights (UHDTV).
	Luma2020
	// Luma2100 is luma with the ITU-R BT.2100 (HDR) weights. They are the same
	// numbers as Luma2020, because both standards use the BT.2020 primaries;
	// Rec. 2100 differs only in its transfer functions (PQ and HLG), which this
	// package does not apply, so the result is identical to Luma2020.
	Luma2100
	// LumaSMPTE240M is luma with the SMPTE 240M weights.
	LumaSMPTE240M

	// Luma601Int is the integer approximation (77R+150G+29B)>>8.
	Luma601Int
	// Luma709Int is the integer approximation (54R+183G+19B)>>8.
	Luma709Int
	// YCoCg is the integer approximation (R+2G+B)>>2, the Y of YCoCg.
	YCoCg

	// LuminanceLinear709 applies the Rec. 709 weights in linear light and re-encodes
	// the result to sRGB, so the gray has the same physical luminance as the
	// color.
	LuminanceLinear709
	// AverageLinear averages the channels in linear light and re-encodes.
	AverageLinear
	// CIELStar is the CIE L* lightness, perceptually uniform, scaled to 0-255.
	CIELStar
	// Oklab is the Oklab L lightness, scaled to 0-255.
	Oklab

	// PCA projects every pixel on the first principal axis of the image's
	// own colors and stretches the result to 0-255. It depends on the whole
	// image, so the same color can map to different grays in different images.
	// It suits photos; on images dominated by color variation (charts, flat
	// illustrations) the axis can be almost orthogonal to brightness and
	// neutral grays then collapse toward a single value.
	PCA

	methodCount
)

var methodInfos = [methodCount]struct{ name, desc string }{
	Average:            {"average", "(R+G+B)/3 on encoded values (gleam)"},
	DecompositionMax:   {"decomposition-max", "max(R,G,B), HSV value"},
	DecompositionMin:   {"decomposition-min", "min(R,G,B)"},
	Lightness:          {"lightness", "(max+min)/2, HSL lightness / mid-range"},
	SingleChannelRed:   {"single-channel-red", "red channel only"},
	SingleChannelGreen: {"single-channel-green", "green channel only"},
	SingleChannelBlue:  {"single-channel-blue", "blue channel only"},
	RMS:                {"rms", "sqrt((R²+G²+B²)/3)"},
	Luma601:            {"luma601", "luma 0.299/0.587/0.114 (NTSC, JPEG, OpenCV, PIL)"},
	Luma709:            {"luma709", "luma 0.2126/0.7152/0.0722 (HDTV, sRGB primaries)"},
	Luma2020:           {"luma2020", "luma 0.2627/0.6780/0.0593 (UHDTV)"},
	Luma2100:           {"luma2100", "luma 0.2627/0.6780/0.0593 (Rec. 2100 HDR, same weights as Rec. 2020)"},
	LumaSMPTE240M:      {"luma-smpte240m", "luma 0.212/0.701/0.087"},
	Luma601Int:         {"luma601-int", "(77R+150G+29B)>>8, integer Rec. 601"},
	Luma709Int:         {"luma709-int", "(54R+183G+19B)>>8, integer Rec. 709"},
	YCoCg:              {"ycocg", "(R+2G+B)>>2, Y of YCoCg"},
	LuminanceLinear709: {"luminance-linear-709", "Rec. 709 weights in linear light, re-encoded to sRGB"},
	AverageLinear:      {"average-linear", "average in linear light, re-encoded to sRGB"},
	CIELStar:           {"cie-lstar", "CIE L* lightness (perceptually uniform), scaled to 0-255"},
	Oklab:              {"oklab", "Oklab L lightness, scaled to 0-255"},
	PCA:                {"pca", "first principal color axis of the image, stretched to 0-255"},
}

func (m Method) valid() bool { return m >= 0 && m < methodCount }

// String returns the short kebab-case name of the method, such as "luma709".
func (m Method) String() string {
	if !m.valid() {
		return fmt.Sprintf("Method(%d)", int(m))
	}
	return methodInfos[m].name
}

// Description returns a one-line description of the method.
func (m Method) Description() string {
	if !m.valid() {
		return ""
	}
	return methodInfos[m].desc
}

// Methods returns every available method in a stable order.
func Methods() []Method {
	ms := make([]Method, methodCount)
	for i := range ms {
		ms[i] = Method(i)
	}
	return ms
}

// Convert returns a grayscale copy of src made with method m.
// The result has the same bounds as src.
func Convert(src image.Image, m Method) (*image.Gray, error) {
	if src == nil {
		return nil, ErrNilImage
	}
	if !m.valid() {
		return nil, fmt.Errorf("%w %d", ErrUnknownMethod, int(m))
	}
	if m == PCA {
		return convertPCA(src), nil
	}
	return convert(src, grayscalerMethods[m]), nil
}

// ConvertWeights converts with custom channel weights applied to the stored
// (gamma-encoded) values, like a channel mixer or a colored lens filter:
// (1, 0, 0) mimics a red filter, (0.5, 0.5, 0) a yellow one. The weights are
// normalized to sum to 1 so brightness is preserved, and they must sum to a
// positive finite number; otherwise the error wraps ErrInvalidWeights.
//
// Use ConvertWeightLinear to apply the weights in linear light instead.
func ConvertWeights(src image.Image, wr, wg, wb float64) (*image.Gray, error) {
	if src == nil {
		return nil, ErrNilImage
	}
	wr, wg, wb, err := normalizeWeights(wr, wg, wb)
	if err != nil {
		return nil, err
	}
	return convert(src, weighted(wr, wg, wb)), nil
}

// ConvertWeightLinear is ConvertWeights with the weights applied in linear
// light: each channel is converted from sRGB to linear light, weighted and
// summed, and the result is re-encoded to sRGB. With the Luma. 709 weights
// (0.2126, 0.7152, 0.0722) it gives the same result as the Luminance method.
func ConvertWeightLinear(src image.Image, wr, wg, wb float64) (*image.Gray, error) {
	if src == nil {
		return nil, ErrNilImage
	}
	wr, wg, wb, err := normalizeWeights(wr, wg, wb)
	if err != nil {
		return nil, err
	}
	return convert(src, func(r, g, b uint8) uint8 {
		y := wr*toLinear[r] + wg*toLinear[g] + wb*toLinear[b]
		return round8(linearToSRGB(y) * 255)
	}), nil
}

// ConvertFunc converts with a per-pixel function supplied by the caller, so a
// method that is not built in still gets this package's decoding, bounds
// handling and parallel row processing.
//
// fn receives the non-premultiplied 8-bit sRGB values of one pixel (alpha is
// ignored) and returns its gray value. It is called exactly once per pixel, in
// no particular order and from several goroutines at the same time, so it must
// be safe for concurrent use: a pure function is ideal, and any state it shares
// (a counter, a cache) needs synchronization. A panic inside f is re-raised in
// the goroutine that called ConvertFunc, so the caller can recover it.
//
// Methods that need whole-image statistics, like PCA, cannot be expressed as a
// per-pixel function.
func ConvertFunc(src image.Image, fn PixelGrayscaler) (*image.Gray, error) {
	if src == nil {
		return nil, ErrNilImage
	}
	if fn == nil {
		return nil, ErrNilFunc
	}
	return convert(src, fn), nil
}

// normalizeWeights scales the weights to sum to 1. The sum must be a positive
// finite number.
func normalizeWeights(wr, wg, wb float64) (float64, float64, float64, error) {
	sum := wr + wg + wb
	if math.IsNaN(sum) || math.IsInf(sum, 0) || sum <= 0 {
		return 0, 0, 0, fmt.Errorf("%w: weights must sum to a positive finite number", ErrInvalidWeights)
	}
	return wr / sum, wg / sum, wb / sum, nil
}

// weighted returns luma with fixed weights on the encoded values.
func weighted(wr, wg, wb float64) PixelGrayscaler {
	return func(r, g, b uint8) uint8 {
		return round8(wr*float64(r) + wg*float64(g) + wb*float64(b))
	}
}

// toLinear maps an 8-bit sRGB value to linear light in 0..1.
var toLinear = func() (t [256]float64) {
	for i := range t {
		c := float64(i) / 255
		if c <= 0.04045 {
			t[i] = c / 12.92
		} else {
			t[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return
}()

// linearToSRGB encodes linear light in 0..1 as an sRGB value in 0..1.
func linearToSRGB(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

var grayscalerMethods = [methodCount]PixelGrayscaler{
	Average:            average,
	DecompositionMax:   decompositionMax,
	DecompositionMin:   decompositionMin,
	Lightness:          lightness,
	SingleChannelRed:   singleChannelRed,
	SingleChannelGreen: singleChannelGreen,
	SingleChannelBlue:  singleChannelBlue,
	RMS:                rms,

	Luma601:  luma601,
	Luma709:  luma709,
	Luma2020: luma2020,
	// Same weights as Luma2020: Luma2100 shares the BT.2020 primaries.
	// TODO: Review the coefficient
	Luma2100:      luma2100,
	LumaSMPTE240M: lumaSMPTE240M,
	Luma601Int:    luma601Int,
	Luma709Int:    luma709Int,
	YCoCg:         ycocg,

	LuminanceLinear709: luminanceLinear709,
	AverageLinear:      averageLinear,
	CIELStar:           cielStar,
	Oklab:              okLab,
	// PCA needs whole-image statistics and is handled by convertPCA.
}

// convert runs fn over every pixel of src.
func convert(src image.Image, fn PixelGrayscaler) *image.Gray {
	in := toNRGBA(src)
	b := in.Bounds()
	out := image.NewGray(b)
	w := b.Dx()
	parallelRows(b.Dy(), func(y0, y1 int) {
		for y := b.Min.Y + y0; y < b.Min.Y+y1; y++ {
			si := in.PixOffset(b.Min.X, y)
			di := out.PixOffset(b.Min.X, y)
			for x := 0; x < w; x++ {
				p := in.Pix[si : si+3 : si+3]
				out.Pix[di] = fn(p[0], p[1], p[2])
				si += 4
				di++
			}
		}
	})
	return out
}

// toNRGBA returns src as non-premultiplied 8-bit RGBA,
// without copying when src already is one.
// The result must not be modified.
func toNRGBA(src image.Image) *image.NRGBA {
	if n, ok := src.(*image.NRGBA); ok {
		return n
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)
	return dst
}
