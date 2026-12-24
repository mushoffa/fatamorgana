package metrics

import (
	"image"
	"image/color"
	"testing"
)

func TestInkSkeletonPolarity(t *testing.T) {
	// 15x9 truth: a 13x5 black (ink) bar on white paper.
	truth := image.NewGray(image.Rect(0, 0, 15, 9))
	for i := range truth.Pix {
		truth.Pix[i] = 255
	}
	for y := 2; y <= 6; y++ {
		for x := 1; x <= 13; x++ {
			truth.SetGray(x, y, color.Gray{Y: ink})
		}
	}
	inside, outside := 0, 0
	for i, v := range inkSkeleton(truth) {
		if !v {
			continue
		}
		x, y := i%15, i/15
		if x >= 1 && x <= 13 && y >= 2 && y <= 6 {
			inside++
		} else {
			outside++
		}
	}
	if outside != 0 || inside == 0 || inside > 15 {
		t.Fatalf("skeleton not on the ink bar: inside=%d outside=%d", inside, outside)
	}
}