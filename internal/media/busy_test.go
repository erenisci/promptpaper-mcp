package media

import (
	"image"
	"testing"
)

func TestBusySpots(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 480, 240))
	// stripes in two places, the right one stronger
	for y := 0; y < 240; y++ {
		for x := 0; x < 480; x++ {
			i := img.PixOffset(x, y)
			img.Pix[i+3] = 255
			if x%4 < 2 && y >= 80 && y < 120 && (x >= 80 && x < 120 || x >= 320 && x < 360) {
				img.Pix[i+1] = uint8(90 + x/3)
			}
		}
	}
	got := BusySpots(img, 2)
	if len(got) != 2 || got[0][0] != 320.0/480 || got[1][0] != 80.0/480 || got[0][1] != 80.0/240 {
		t.Errorf("spots: %v", got)
	}
	if tiny := BusySpots(image.NewRGBA(image.Rect(0, 0, 4, 4)), 3); len(tiny) != 1 || tiny[0] != [4]float64{0, 0, 1, 1} {
		t.Errorf("a tiny picture: %v", tiny)
	}
}
