package metrics

import (
	"image"
)

const (
	foreground uint8 = 255 // white
)

// Report holds every metric for one prediction/ground-truth pair.
type Report struct {
	Confusion      Confusion
	Precision      float64
	Recall         float64
	F1             float64
	Accuracy       float64
	MSE            float64
	PSNR           float64
	PseudoRecall   float64
	PseudoFMeasure float64
	DRD            float64
}

// Confusion holds the pixel counts of a binary comparison.
// Foreground pixels are the positive class.
type Confusion struct {
	TP, FP, FN, TN int
}

// NewConfusion compares a predicted image against a ground-truth image.
func NewConfusion(pred, truth *image.Gray) (Confusion, error) {
	var c Confusion
	if err := compatible(pred, truth); err != nil {
		return c, err
	}

	return confusion(mask(pred), mask(truth)), nil
}

// confusion counts TP/FP/FN/TN over two equally sized masks.
func confusion(p, t []bool) Confusion {
	var c Confusion
	for i := range p {
		switch {
		case p[i] && t[i]:
			c.TP++
		case p[i] && !t[i]:
			c.FP++
		case !p[i] && t[i]:
			c.FN++
		default:
			c.TN++
		}
	}
	return c
}

// Precision = TP / (TP + FP). Returns 0 when undefined.
func (c Confusion) Precision() float64 { return div(float64(c.TP), float64(c.TP+c.FP)) }

// Recall = TP / (TP + FN). Returns 0 when undefined.
func (c Confusion) Recall() float64 { return div(float64(c.TP), float64(c.TP+c.FN)) }

// F1 is the harmonic mean of precision and recall: 2TP / (2TP + FP + FN).
func (c Confusion) F1() float64 {
	return div(float64(2*c.TP), float64(2*c.TP+c.FP+c.FN))
}

// Accuracy = (TP + TN) / total. Returns 0 for an empty image.
func (c Confusion) Accuracy() float64 {
	return div(float64(c.TP+c.TN), float64(c.TP+c.FP+c.FN+c.TN))
}

// Evaluate computes all metrics for pred against truth. 
// It is equivalent to calling each function separately, 
// but converts the images to masks and 
// computes the ground-truth skeleton only once.
func Evaluate(pred, truth *image.Gray) (Report, error) {
	if err := compatible(pred, truth); err != nil {
		return Report{}, err
	}

	p, t := mask(pred), mask(truth)
	b := truth.Bounds()
	c := confusion(p, t)
	m := mse(c)
	rs := pseudoRecall(p, truth)

	return Report{
		Confusion:      c,
		Precision:      c.Precision(),
		Recall:         c.Recall(),
		F1:             c.F1(),
		Accuracy:       c.Accuracy(),
		MSE:            m,
		PSNR:           PSNRFromMSE(m, 255),
		PseudoRecall:   rs,
		PseudoFMeasure: pFM(rs, c.Precision()),
		DRD:            drd(p, t, b.Dx(), b.Dy()),
	}, nil
}

// compatible checks that a prediction and its ground truth can be compared.
// Their origins may differ; only the dimensions must match.
func compatible(pred, truth *image.Gray) error {
	if pred == nil || truth == nil {
		return ErrNilImage
	}
	pb, tb := pred.Bounds(), truth.Bounds()
	if pb.Dx() != tb.Dx() || pb.Dy() != tb.Dy() {
		return ErrSizeMismatch
	}
	return nil
}

// mask returns the foreground map as a flat, row-major slice of width*height values
// true where the pixel is foreground.
// Index y*width+x is the pixel at (Bounds().Min.X+x, Bounds().Min.Y+y).
func mask(img *image.Gray) []bool {
	r := img.Bounds()
	w := r.Dx()
	m := make([]bool, w*r.Dy())

	for y := 0; y < r.Dy(); y++ {
		row := img.Pix[img.PixOffset(r.Min.X, r.Min.Y+y):][:w]
		for x, v := range row {
			m[y*w+x] = v == foreground
		}
	}

	return m
}

func div(n, d float64) float64 {
	if d == 0 {
		return 0
	}
	return n / d
}
