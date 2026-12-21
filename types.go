package fatamorgana

import (
	"strings"
)

type ImageType int

const (
	UNKOWN ImageType = iota
	BMP
	JPEG
	PNG
	TIFF
)

func (e ImageType) String() string {
	return [...]string{"unknown", "bmp", "jpeg", "png", "tiff"}[e]
}

// formatType maps a decoder format name or a file extension to an ImageType.
// A leading dot and letter case are ignored, so "png", ".png" and "PNG" all
// give PNG, and "tif" and "tiff" both give TIFF.
// Anything it does not recognize gives UNKOWN.
func formatType(format string) ImageType {
	switch strings.ToLower(strings.TrimPrefix(format, ".")) {
	case "bmp":
		return BMP
	case "jpeg", "jpg":
		return JPEG
	case PNG.String():
		return PNG
	case "tiff", "tif":
		return TIFF
	}

	return UNKOWN
}
