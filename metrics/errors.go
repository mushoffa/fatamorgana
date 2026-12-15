package metrics

import (
	"errors"
)

var (
	// ErrSizeMismatch is returned when the two images have different dimensions.
	ErrSizeMismatch = errors.New("metrics: image dimensions do not match")

	// ErrNilImage is returned when an image argument is nil.
	ErrNilImage = errors.New("metrics: nil image")
)
