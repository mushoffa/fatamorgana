package metrics

import (
	"image"
	"testing"
)

func TestInkIsPositive(t *testing.T) {
	// truth: ink at pixel 0; prediction: ink at pixels 0 and 1
	truth := &image.Gray{Pix: []uint8{0, 255, 255, 255}, Stride: 4, Rect: image.Rect(0, 0, 4, 1)}
	pred := &image.Gray{Pix: []uint8{0, 0, 255, 255}, Stride: 4, Rect: image.Rect(0, 0, 4, 1)}
	c := confusion(mask(pred), mask(truth))
	if c.TP != 1 || c.FP != 1 || c.FN != 0 || c.TN != 2 {
		t.Fatalf("got %+v, want TP=1 FP=1 FN=0 TN=2", c)
	}
}