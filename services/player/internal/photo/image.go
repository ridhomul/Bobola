package photo

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
)

const (
	// MaxUploadBytes is the largest accepted request file.
	MaxUploadBytes = 5 << 20
	// MaxDimension is the largest accepted width or height.
	MaxDimension = 4096
	// MinDimension is the smallest accepted width or height.
	MinDimension = 64
)

var (
	// ErrUnsupported means the file is not a decodable JPEG or PNG.
	ErrUnsupported = errors.New("unsupported image format")
	// ErrTooLarge means the upload exceeds MaxUploadBytes.
	ErrTooLarge = errors.New("image file is too large")
	// ErrDimensions means the image dimensions are outside the accepted range.
	ErrDimensions = errors.New("image dimensions are out of range")
)

// Normalize decodes a JPEG or PNG, applies a white background, and re-encodes
// it as a JPEG. Re-encoding strips EXIF and other embedded metadata.
func Normalize(data []byte) ([]byte, error) {
	if len(data) > MaxUploadBytes {
		return nil, ErrTooLarge
	}

	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}
	if format != "jpeg" && format != "png" {
		return nil, ErrUnsupported
	}
	if config.Width < MinDimension || config.Height < MinDimension ||
		config.Width > MaxDimension || config.Height > MaxDimension {
		return nil, ErrDimensions
	}

	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupported
	}

	bounds := source.Bounds()
	canvas := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), source, bounds.Min, draw.Over)

	var output bytes.Buffer
	if err := jpeg.Encode(&output, canvas, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("encode profile photo: %w", err)
	}
	return output.Bytes(), nil
}
