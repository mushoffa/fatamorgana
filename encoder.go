package fatamorgana

import (
	"bytes"
	"encoding/base64"
	"golang.org/x/image/tiff"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/bmp"
)

type Encode func(io.Writer, image.Image) error

var (
	BMPEncoder  Encode = bmpEncoder()
	JPEGEncoder Encode = jpegEncoder()
	PNGEncoder  Encode = pngEncoder()
	TIFFEncoder Encode = tiffEncoder()
)

var encoders = map[ImageType]Encode{
	BMP:  bmpEncoder(),
	JPEG: jpegEncoder(),
	PNG:  pngEncoder(),
	TIFF: tiffEncoder(),
}

// encode writes img in the given format. It is shared by Image, GrayImage and BinaryImage.
func encode(format ImageType, img image.Image) ([]byte, error) {
	encoder, ok := encoders[format]
	if !ok {
		return nil, ErrUnsupportedFormat
	}

	buffer := new(bytes.Buffer)
	if err := encoder(buffer, img); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// encodeBase64 encodes img in the given format as a standard base64 string.
func encodeBase64(format ImageType, img image.Image) (string, error) {
	data, err := encode(format, img)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(data), nil
}

func bmpEncoder() Encode {
	return func(w io.Writer, img image.Image) error {
		return bmp.Encode(w, img)
	}
}

func jpegEncoder() Encode {
	return func(w io.Writer, img image.Image) error {
		return jpeg.Encode(w, img, &jpeg.Options{Quality: 100})
	}
}

func pngEncoder() Encode {
	return func(w io.Writer, img image.Image) error {
		return png.Encode(w, img)
	}
}

func tiffEncoder() Encode {
	return func(w io.Writer, img image.Image) error {
		return tiff.Encode(w, img, &tiff.Options{Compression: tiff.Deflate})
	}
}
