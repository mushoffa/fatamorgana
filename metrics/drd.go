package metrics

import (
	"image"
	"math"
	"slices"
)

const (
	drdWindow = 5 // weight matrix is 5x5
	drdBlock  = 8 // NUBN is counted over 8x8 blocks
)

// DRD is the Distance Reciprocal Distortion measure (Lu et al., 2004).
// For every pixel where pred differs from truth, the distortion is the
// weighted count of ground-truth pixels in the surrounding 5x5 window that
// differ from the pred value at that pixel. The sum is divided by NUBN, the
// number of non-uniform 8x8 blocks in the ground truth. Lower is better.
//
// Window pixels outside the image are ignored. Only full 8x8 blocks count toward
// NUBN: partial blocks at the right and bottom edges are skipped, as in the
// DIBCO evaluation tool.
//
// The ratio is undefined when NUBN is 0. DRD then returns 0 if pred matches
// truth exactly and +Inf otherwise.
func DRD(pred, truth *image.Gray) (float64, error) {
	if err := compatible(pred, truth); err != nil {
		return 0, err
	}

	b := truth.Bounds()
	return drd(mask(pred), mask(truth), b.Dx(), b.Dy()), nil
}

// drd is DRD for already computed w×h masks.
func drd(p, t []bool, w, h int) float64 {
	weights := drdWeights()
	r := drdWindow / 2

	var total float64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			pv := p[y*w+x]
			if pv == t[y*w+x] {
				continue
			}
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					xx, yy := x+dx, y+dy
					if xx < 0 || yy < 0 || xx >= w || yy >= h {
						continue
					}
					if t[yy*w+xx] != pv {
						total += weights[dy+r][dx+r]
					}
				}
			}
		}
	}

	nubn := 0
	for by := 0; by+drdBlock <= h; by += drdBlock {
		for bx := 0; bx+drdBlock <= w; bx += drdBlock {
			var fg, bg bool
			for y := by; y < by+drdBlock; y++ {
				for x := bx; x < bx+drdBlock; x++ {
					if t[y*w+x] {
						fg = true
					} else {
						bg = true
					}
				}
			}
			if fg && bg {
				nubn++
			}
		}
	}
	if nubn == 0 {
		if slices.Equal(p, t) {
			return 0
		}
		return math.Inf(1)
	}
	return total / float64(nubn)
}

// drdWeights returns the 5x5 normalized reciprocal-distance matrix:
// w(dx,dy) = 1/sqrt(dx^2+dy^2), centre 0, entries sum to 1.
func drdWeights() [drdWindow][drdWindow]float64 {
	var w [drdWindow][drdWindow]float64
	var sum float64
	r := drdWindow / 2
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			v := 1 / math.Hypot(float64(dx), float64(dy))
			w[dy+r][dx+r] = v
			sum += v
		}
	}
	for i := range w {
		for j := range w[i] {
			w[i][j] /= sum
		}
	}
	return w
}
