package main

import (
	"image"
	"image/color"
	"testing"

	"github.com/erenisci/promptpaper-mcp/internal/we"
)

func TestCropTo(t *testing.T) {
	// 16 x 8 art pixels saved at 4x, in a checkerboard
	art := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			c := color.NRGBA{20, 20, 20, 255}
			if (x/4+y/4)%2 == 0 {
				c = color.NRGBA{230, 200, 60, 255}
			}
			art.SetNRGBA(x, y, c)
		}
	}
	// a crop that falls inside art pixels is moved to their edges
	got := cropTo(art, []float64{0.1, 0.1, 0.9, 0.9}, true)
	b := got.Bounds()
	if b.Dx()%4 != 0 || b.Dy()%4 != 0 || we.PixelSize(got) != 4 {
		t.Fatalf("crop %v, pixel size %d", b, we.PixelSize(got))
	}
	if cropTo(art, nil, true) != image.Image(art) {
		t.Fatal("no crop keeps the picture")
	}
}
