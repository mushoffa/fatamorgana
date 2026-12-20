package grayscale

import (
	"image"
	"math"
)

type vec3 [3]float64

func (a vec3) dot(b vec3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// convertPCA projects each pixel on the first principal component of the
// image's RGB distribution and stretches the projection to 0..255. The axis is
// oriented so brighter colors (by Rec. 709 luma) still map to higher values.
// Uniform images fall back to Luma709.
func convertPCA(src image.Image) *image.Gray {
	in := toNRGBA(src)
	b := in.Bounds()
	out := image.NewGray(b)
	n := float64(b.Dx()) * float64(b.Dy())
	if n == 0 {
		return out
	}

	var mean vec3
	eachPixel(in, func(c vec3) {
		for i := range mean {
			mean[i] += c[i]
		}
	})
	for i := range mean {
		mean[i] /= n
	}

	var cov [3][3]float64
	eachPixel(in, func(c vec3) {
		d := vec3{c[0] - mean[0], c[1] - mean[1], c[2] - mean[2]}
		for i := 0; i < 3; i++ {
			for j := i; j < 3; j++ {
				cov[i][j] += d[i] * d[j]
			}
		}
	})
	for i := 0; i < 3; i++ {
		for j := i; j < 3; j++ {
			cov[i][j] /= n
			cov[j][i] = cov[i][j]
		}
	}

	axis, ok := principalAxis(cov)
	if !ok {
		return convert(src, grayscalerMethods[Luma709])
	}

	// The mean shifts every projection equally, so min-max stretching makes
	// subtracting it unnecessary.
	lo, hi := math.Inf(1), math.Inf(-1)
	eachPixel(in, func(c vec3) {
		p := axis.dot(c)
		lo = math.Min(lo, p)
		hi = math.Max(hi, p)
	})
	if hi-lo < 1e-9 {
		return convert(src, grayscalerMethods[Luma709])
	}

	scale := 255 / (hi - lo)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		si := in.PixOffset(b.Min.X, y)
		di := out.PixOffset(b.Min.X, y)
		for x := b.Min.X; x < b.Max.X; x++ {
			c := vec3{float64(in.Pix[si]), float64(in.Pix[si+1]), float64(in.Pix[si+2])}
			out.Pix[di] = round8((axis.dot(c) - lo) * scale)
			si += 4
			di++
		}
	}
	return out
}

// principalAxis finds the dominant eigenvector of a symmetric positive
// semi-definite 3x3 matrix by power iteration. It reports false when the
// matrix is (numerically) zero, meaning the image has a single color.
func principalAxis(cov [3][3]float64) (vec3, bool) {
	luma := vec3{0.2126, 0.7152, 0.0722}
	// Start from luma, but also try the unit axes in case luma happens to be
	// orthogonal to the dominant direction (e.g. two isoluminant colors).
	starts := []vec3{luma, {1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

	for _, v := range starts {
		null := false
		for iter := 0; iter < 500; iter++ {
			var nv vec3
			for i := 0; i < 3; i++ {
				nv[i] = cov[i][0]*v[0] + cov[i][1]*v[1] + cov[i][2]*v[2]
			}
			norm := math.Sqrt(nv.dot(nv))
			if norm < 1e-9 {
				null = true
				break
			}
			var delta float64
			for i := range nv {
				nv[i] /= norm
				delta += math.Abs(nv[i] - v[i])
			}
			v = nv
			if delta < 1e-12 {
				break
			}
		}
		if null {
			continue
		}
		if v.dot(luma) < 0 {
			for i := range v {
				v[i] = -v[i]
			}
		}
		return v, true
	}
	return vec3{}, false
}

func eachPixel(img *image.NRGBA, fn func(c vec3)) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		i := img.PixOffset(b.Min.X, y)
		for x := b.Min.X; x < b.Max.X; x++ {
			fn(vec3{float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])})
			i += 4
		}
	}
}
