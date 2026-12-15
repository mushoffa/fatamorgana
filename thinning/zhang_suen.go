package thinning

import (
	"image"
	"image/color"
)

// foreground is the pixel value treated as foreground (white).
const foreground uint8 = 255

// ZhangSuen thins the foreground of img to a one-pixel-wide skeleton with the
// Zhang-Suen parallel thinning algorithm (Zhang and Suen, 1984).
func ZhangSuen(img *image.Gray) *image.Gray {
	if img == nil || img.Bounds().Empty() {
		return nil
	}

	r := img.Bounds()
	w, h := r.Dx(), r.Dy()

	v := make([]bool, w*h)
	for y := 0; y < h; y++ {
		row := img.Pix[img.PixOffset(r.Min.X, r.Min.Y+y):][:w]
		for x, p := range row {
			v[y*w+x] = p == foreground
		}
	}

	at := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < w && y < h && v[y*w+x]
	}

	for changed := true; changed; {
		changed = false

		for pass := 0; pass < 2; pass++ {
			var del []int

			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if !at(x, y) {
						continue
					}

					// Neighbours clockwise from north: P2..P9.
					p := [8]bool{
						at(x, y-1), at(x+1, y-1), at(x+1, y), at(x+1, y+1),
						at(x, y+1), at(x-1, y+1), at(x-1, y), at(x-1, y-1),
					}

					// n is the number of foreground neighbours and a the number
					// of background-to-foreground transitions around the pixel.
					n, a := 0, 0
					for i := 0; i < 8; i++ {
						if p[i] {
							n++
						}
						if !p[i] && p[(i+1)%8] {
							a++
						}
					}
					if n < 2 || n > 6 || a != 1 {
						continue
					}

					var c1, c2 bool
					if pass == 0 {
						c1 = !(p[0] && p[2] && p[4])
						c2 = !(p[2] && p[4] && p[6])
					} else {
						c1 = !(p[0] && p[2] && p[6])
						c2 = !(p[0] && p[4] && p[6])
					}
					if c1 && c2 {
						del = append(del, y*w+x)
					}
				}
			}

			// Deletions are applied after the whole pass so that the pass
			// is independent of the scan order.
			for _, i := range del {
				v[i] = false
			}
			if len(del) > 0 {
				changed = true
			}
		}
	}

	out := image.NewGray(r)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if v[y*w+x] {
				out.SetGray(r.Min.X+x, r.Min.Y+y, color.Gray{Y: foreground})
			}
		}
	}

	return out
}
