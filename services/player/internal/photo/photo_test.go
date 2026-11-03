package photo

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 31, G: 92, B: 58, A: 255})
		}
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buffer.Bytes()
}

func TestNormalizeProducesJPEG(t *testing.T) {
	normalized, err := Normalize(testPNG(t, 64, 64))
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}

	config, format, err := image.DecodeConfig(bytes.NewReader(normalized))
	if err != nil {
		t.Fatalf("decode normalized image: %v", err)
	}
	if format != "jpeg" {
		t.Errorf("format = %q, want jpeg", format)
	}
	if config.Width != 64 || config.Height != 64 {
		t.Errorf("dimensions = %dx%d, want 64x64", config.Width, config.Height)
	}
}

func TestNormalizeRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{
			name: "not an image",
			data: []byte("not an image"),
			want: ErrUnsupported,
		},
		{
			name: "too many bytes",
			data: make([]byte, MaxUploadBytes+1),
			want: ErrTooLarge,
		},
		{
			name: "too small",
			data: testPNG(t, 32, 32),
			want: ErrDimensions,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Normalize(test.data); !errors.Is(err, test.want) {
				t.Fatalf("Normalize() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestLocalStoreLifecycle(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStore() error = %v", err)
	}

	ctx := context.Background()
	id := uuid.New()
	data := testPNG(t, 64, 64)

	name, err := store.Save(ctx, id, data)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if !strings.HasPrefix(name, id.String()+"-") || !strings.HasSuffix(name, ".jpg") {
		t.Errorf("name = %q", name)
	}

	file, err := store.Open(ctx, name)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	stored, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read photo: %v", err)
	}
	_ = file.Close()
	if !bytes.Equal(stored, data) {
		t.Error("stored photo differs from input")
	}

	if err := store.Delete(ctx, name); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := store.Open(ctx, name); !errors.Is(err, ErrNotFound) {
		t.Errorf("Open() after delete error = %v, want ErrNotFound", err)
	}
}
