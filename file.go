package fatamorgana

import (
	"image"
	"os"
	"path/filepath"
)

func Open(path string) (*Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return decode(file)
}

func write(img image.Image, format ImageType, path, filename string) error {
	encoder, ok := encoders[format]
	if !ok {
		return ErrUnsupportedFormat
	}

	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return err
	}

	file, err := os.Create(filepath.Join(path, filename))
	if err != nil {
		return err
	}
	defer file.Close()

	return encoder(file, img)
}
