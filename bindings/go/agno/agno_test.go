package agno_test

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethanrous/agno/bindings/go/agno"
)

func openBlank(t *testing.T, width, height int) *agno.Image {
	t.Helper()

	path := filepath.Join(t.TempDir(), "blank.png")

	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}

	img, err := agno.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { img.Close() })

	return img
}

func TestResizeKeepsThinImagesVisible(t *testing.T) {
	for _, size := range [][2]int{{1000, 2}, {2, 1000}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			resized, err := openBlank(t, size[0], size[1]).Resize(0.1)
			if err != nil {
				t.Fatal(err)
			}
			defer resized.Close()

			if w, h := resized.Dimensions(); min(w, h) != 1 || max(w, h) != 100 {
				t.Errorf("got %dx%d, want the short side at 1 and the long side at 100", w, h)
			}
		})
	}
}

func TestResizeRejectsInvalidScale(t *testing.T) {
	for _, scale := range []float64{0, -1, math.NaN(), math.Inf(-1)} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			img := openBlank(t, 10, 10)

			if _, err := img.Resize(scale); err == nil {
				t.Error("expected an error")
			}

			if w, h := img.Dimensions(); w != 10 || h != 10 {
				t.Errorf("receiver is %dx%d after a rejected scale, want 10x10", w, h)
			}
		})
	}
}

func TestResizeRejectsOversizedResult(t *testing.T) {
	for _, scale := range []float64{1e6, math.MaxFloat64, math.Inf(1)} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			if _, err := openBlank(t, 10, 10).Resize(scale); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
