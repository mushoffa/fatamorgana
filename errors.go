package fatamorgana

import (
	"errors"
)

var (
	// ErrUnsupportedFormat is returned when an image has no encoder for its format.
	ErrUnsupportedFormat = errors.New("fatamorgana: unsupported image format")

	// ErrNotBinary is returned by NewBinaryImage when the image has pixels other than 0 and 255.
	ErrNotBinary = errors.New("fatamorgana: image has pixels other than 0 and 255")
)
