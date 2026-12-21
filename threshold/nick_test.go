package threshold

import (
	"errors"
	"image"
	"math"
	"testing"
)

var _ Algorithm = NICKOptions{}

// referenceNICK recomputes every window from scratch.
func referenceNICK(img *image.Gray, window int, k float64) [][]uint8 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	half := window / 2
	out := make([][]uint8, h)
	for y := 0; y < h; y++ {
		out[y] = make([]uint8, w)
		for x := 0; x < w; x++ {
			var sum, sq, n float64
			for yy := max(y-half, 0); yy <= min(y+half, h-1); yy++ {
				for xx := max(x-half, 0); xx <= min(x+half, w-1); xx++ {
					v := float64(img.GrayAt(b.Min.X+xx, b.Min.Y+yy).Y)
					sum += v
					sq += v * v
					n++
				}
			}
			mean := sum / n
			out[y][x] = clampUint8(mean + k*math.Sqrt((sq-mean*mean)/n))
		}
	}
	return out
}

func equalMaps(t *testing.T, got, want [][]uint8) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("rows = %d, want %d", len(got), len(want))
	}
	for y := range want {
		if len(got[y]) != len(want[y]) {
			t.Fatalf("row %d has %d columns, want %d", y, len(got[y]), len(want[y]))
		}
		for x := range want[y] {
			if got[y][x] != want[y][x] {
				t.Fatalf("T(%d,%d) = %d, want %d", x, y, got[y][x], want[y][x])
			}
		}
	}
}

func TestNICKErrors(t *testing.T) {
	// Given a nil image or an image with no pixels
	// When NICK is called
	// Then it returns ErrEmptyImage
	for _, img := range []*image.Gray{nil, image.NewGray(image.Rect(0, 0, 0, 0))} {
		if _, err := NICK(img, NICKOptions{}); !errors.Is(err, ErrEmptyImage) {
			t.Errorf("err = %v, want ErrEmptyImage", err)
		}
	}

	// Given a valid image and a window that is negative or even
	// When NICK is called, directly or through Compute
	// Then it returns ErrInvalidWindow
	for _, win := range []int{-3, -1, 2, 10} {
		if _, err := NICK(filled(4, 4, 10), NICKOptions{Window: win}); !errors.Is(err, ErrInvalidWindow) {
			t.Errorf("window %d err = %v, want ErrInvalidWindow", win, err)
		}
		if _, err := (NICKOptions{Window: win}).Compute(filled(4, 4, 10)); !errors.Is(err, ErrInvalidWindow) {
			t.Errorf("Compute window %d err = %v, want ErrInvalidWindow", win, err)
		}
	}
}

func TestNICKUniformImage(t *testing.T) {
	// Given a uniform image of value 200
	img := filled(51, 51, 200)

	// When NICK is called
	got, err := NICK(img, NICKOptions{Window: 25, K: -0.2})
	if err != nil {
		t.Fatal(err)
	}

	// Then every threshold is very close to m*(1+K) = 160
	for y, row := range got {
		for x, v := range row {
			if v != 160 {
				t.Fatalf("T(%d,%d) = %d, want 160", x, y, v)
			}
		}
	}
}

func TestNICKDefaults(t *testing.T) {
	// Given a random image
	img := randomGray(image.Rect(0, 0, 40, 40), 2)

	// When NICK is called with zero-value options and with the defaults spelled out
	a, err := NICK(img, NICKOptions{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NICK(img, NICKOptions{Window: DefaultNICKWindow, K: DefaultNICKK})
	if err != nil {
		t.Fatal(err)
	}

	// Then both produce identical threshold maps
	equalMaps(t, a, b)
}

func TestNICKMatchesReference(t *testing.T) {
	cases := []struct {
		w, h, win int
		k         float64
	}{
		{1, 1, 3, -0.1},
		{8, 6, 1, -0.1},
		{8, 6, 3, -0.2},
		{17, 11, 5, -0.15},
		{30, 25, 15, -0.1},
		{10, 10, 31, -0.2}, // window larger than the image
		{1, 40, 7, -0.1},
		{40, 1, 7, -0.1},
	}
	for i, tc := range cases {
		// Given a random image and a set of NICK parameters
		img := randomGray(image.Rect(0, 0, tc.w, tc.h), int64(i))

		// When NICK is run
		got, err := NICK(img, NICKOptions{Window: tc.win, K: tc.k})
		if err != nil {
			t.Fatal(err)
		}

		// Then it matches the brute-force reference at every pixel
		equalMaps(t, got, referenceNICK(img, tc.win, tc.k))
	}
}

func TestNICKSubImage(t *testing.T) {
	// Given a sub-image with a non-zero origin
	big := randomGray(image.Rect(0, 0, 40, 40), 3)
	sub := big.SubImage(image.Rect(6, 4, 29, 25)).(*image.Gray)

	// When NICK is run through the Algorithm interface
	at, err := NICKOptions{Window: 9}.Compute(sub)
	if err != nil {
		t.Fatal(err)
	}

	// Then thresholds are indexed from the region's corner and ignore pixels outside it
	for y, row := range referenceNICK(sub, 9, DefaultNICKK) {
		for x, want := range row {
			if got := at(x, y); got != want {
				t.Fatalf("T(%d,%d) = %d, want %d", x, y, got, want)
			}
		}
	}
}

func TestNICKLowerKMarksLessInk(t *testing.T) {
	// Given a random image
	img := randomGray(image.Rect(0, 0, 64, 64), 4)

	// When NICK is run with both ends of the suggested K range
	mild, err := NICK(img, NICKOptions{K: -0.1})
	if err != nil {
		t.Fatal(err)
	}
	strong, err := NICK(img, NICKOptions{K: -0.2})
	if err != nil {
		t.Fatal(err)
	}

	// Then K = -0.2 never has a higher threshold, so it never marks more ink
	for y := range mild {
		for x := range mild[y] {
			if strong[y][x] > mild[y][x] {
				t.Fatalf("T(%d,%d): K=-0.2 gives %d > K=-0.1 gives %d", x, y, strong[y][x], mild[y][x])
			}
		}
	}
}

func BenchmarkNICK(b *testing.B) {
	img := randomGray(image.Rect(0, 0, 1024, 1024), 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := NICK(img, NICKOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}
