package threshold

import "image"

// forEachWindow calls fn for every pixel of img in row-major order, with the
// pixel count n, the sum and the sum of squares of the window×window
// neighborhood centered on it, clipped at the image borders. Coordinates are
// relative to img.Bounds().Min. window must be a positive odd number and img
// must not be empty.
//
// It keeps one running total per column and slides them down the image, so it
// runs in O(width*height) time for any window size and uses O(width) memory.
func forEachWindow(img *image.Gray, window int, fn func(x, y, n int, sum, sqSum int64)) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	half := window / 2

	// colSum[x] and colSq[x] cover column x over rows [top, bottom).
	colSum := make([]int64, w)
	colSq := make([]int64, w)
	top, bottom := 0, 0

	row := func(y int) []uint8 {
		off := img.PixOffset(b.Min.X, b.Min.Y+y)
		return img.Pix[off : off+w]
	}

	for y := 0; y < h; y++ {
		for ; bottom < min(y+half+1, h); bottom++ {
			for x, v := range row(bottom) {
				p := int64(v)
				colSum[x] += p
				colSq[x] += p * p
			}
		}
		for ; top < y-half; top++ {
			for x, v := range row(top) {
				p := int64(v)
				colSum[x] -= p
				colSq[x] -= p * p
			}
		}

		// sum and sqSum cover columns [left, right) of the column totals.
		var sum, sqSum int64
		left, right := 0, 0
		for x := 0; x < w; x++ {
			for ; right < min(x+half+1, w); right++ {
				sum += colSum[right]
				sqSum += colSq[right]
			}
			for ; left < x-half; left++ {
				sum -= colSum[left]
				sqSum -= colSq[left]
			}
			fn(x, y, (right-left)*(bottom-top), sum, sqSum)
		}
	}
}

// newThresholdMap returns an h×w map, indexed [y][x], backed by one allocation.
func newThresholdMap(w, h int) [][]uint8 {
	out := make([][]uint8, h)
	buf := make([]uint8, w*h)
	for y := range out {
		out[y] = buf[y*w : (y+1)*w : (y+1)*w]
	}
	return out
}

// windowSum returns the sum over [x0,x1)×[y0,y1) from an integral image.
func windowSum(integral []int64, stride, x0, y0, x1, y1 int) int64 {
	return integral[y1*stride+x1] - integral[y0*stride+x1] -
		integral[y1*stride+x0] + integral[y0*stride+x0]
}
