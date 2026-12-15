package fatamorgana

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

type Encode func(io.Writer, image.Image) error

var (
	JPEGEncoder Encode = jpegEncoder()
	PNGEncoder  Encode = pngEncoder()
)

var encoders = map[ImageType]Encode{
	JPEG: jpegEncoder(),
	PNG:  pngEncoder(),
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
