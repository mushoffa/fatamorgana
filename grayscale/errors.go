package grayscale

import (
	"errors"
)

var (
	ErrNilImage       = errors.New("grayscale: nil image")
	ErrUnknownMethod  = errors.New("grayscale: unknown method")
	ErrInvalidWeights = errors.New("grayscale: invalid weights")
	ErrNilFunc        = errors.New("grayscale: nil function")
)
