package metrics

import (
	"image"
	"image/color"
	"math"

	"github.com/mushoffa/fatamorgana/thinning"
)

const (
	thinIn  = 255 // gray level thinning.ZhangSuen treats as foreground in its input
	thinOut = 255 // gray level it uses for skeleton pixels in its output
)

// MSE returns the mean squared error between a and b on the 0..255 scale.
// For binary images it equals 255² times the fraction of pixels that differ.
func MSE(a, b *image.Gray) (float64, error) {
	c, err := NewConfusion(a, b)
	if err != nil {
		return 0, err
	}
	return mse(c), nil
}

// mse is the mean squared error implied by a confusion matrix of binary images.
func mse(c Confusion) float64 {
	total := c.TP + c.FP + c.FN + c.TN
	return div(float64(c.FP+c.FN), float64(total)) * 255 * 255
}

// PSNR returns the peak signal-to-noise ratio in dB with peak 255.
// Identical images yield +Inf.
func PSNR(a, b *image.Gray) (float64, error) {
	mse, err := MSE(a, b)
	if err != nil {
		return 0, err
	}
	return PSNRFromMSE(mse, 255), nil
}

// PSNRFromMSE converts an MSE to PSNR given the peak value (e.g. 255, or 1 for 0/1 data).
func PSNRFromMSE(mse, peak float64) float64 {
	if mse == 0 {
		return math.Inf(1)
	}
	return 10 * math.Log10(peak*peak/mse)
}

// PR (PseudoRecall) is the recall measured against the skeleton of the ground truth
// the fraction of skeleton pixels that are foreground in pred.
// Returns 0 if the ground truth has no foreground.
// default: using ZhangSuen thinning algorithm
func PR(pred, truth *image.Gray) (float64, error) {
	if err := compatible(pred, truth); err != nil {
		return 0, err
	}

	return pseudoRecall(mask(pred), truth), nil
}

// pseudoRecall is PseudoRecall for an already computed prediction mask.
func pseudoRecall(p []bool, truth *image.Gray) float64 {
	skeleton := inkSkeleton(truth)
	if skeleton == nil {
		return 0 // empty image
	}

	var hit, total int
	for i, v := range skeleton {
		if v {
			total++
			if p[i] {
				hit++
			}
		}
	}
	return div(float64(hit), float64(total))
}

// PFM (p-FM) or Pseudo-F-Measure is the F-measure computed with the pseudo-recall
// (recall against the skeletonized ground truth) and the ordinary precision:
//
//	p-FM = 2 * PseudoRecall * Precision / (PseudoRecall + Precision)
//
// This is the simplified definition used in the DIBCO/PHIBC reports; it does
// not use the per-pixel recall/precision weight maps of the original paper.
func PFM(pred, truth *image.Gray) (float64, error) {
	rs, err := PR(pred, truth)
	if err != nil {
		return 0, err
	}
	c, err := NewConfusion(pred, truth)
	if err != nil {
		return 0, err
	}
	return pFM(rs, div(float64(c.TP), float64(c.TP+c.FP))), nil
}

// pFM combines a pseudo-recall and a precision into the pseudo F-measure.
func pFM(pseudoRecall, precision float64) float64 {
	return div(2*pseudoRecall*precision, pseudoRecall+precision)
}

// inkSkeleton returns the Zhang-Suen skeleton of the ground-truth ink
// as a row-major mask (true on skeleton pixels).
func inkSkeleton(truth *image.Gray) []bool {
	r := truth.Bounds()
	in := image.NewGray(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			v := uint8(255 - thinIn)
			if truth.GrayAt(x, y).Y == ink {
				v = thinIn
			}
			in.SetGray(x, y, color.Gray{Y: v})
		}
	}

	sk := thinning.ZhangSuen(in)
	if sk == nil {
		return nil // empty image
	}

	sb := sk.Bounds()
	w, h := r.Dx(), r.Dy()
	m := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m[y*w+x] = sk.GrayAt(sb.Min.X+x, sb.Min.Y+y).Y == thinOut
		}
	}
	return m
}