package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// A dark line on skin that went down is followed, and skin far from it stays.
func TestBetween(t *testing.T) {
	face := func(line float64) *image.RGBA {
		m := image.NewRGBA(image.Rect(0, 0, 160, 120))
		for y := range 120 {
			for x := range 160 {
				at := line - 12*math.Pow((float64(x)-80)/60, 2)
				dark := math.Exp(-math.Pow((float64(y)-at)/3, 2))
				if x < 20 || x >= 140 {
					dark = 0
				}
				m.SetRGBA(x, y, color.RGBA{uint8(210 - 170*dark), uint8(170 - 140*dark), uint8(150 - 120*dark), 255})
			}
		}
		return m
	}
	f := between(face(50), face(58))
	if v := f.y[54*f.w+80]; v < 6 || v > 10 {
		t.Errorf("the lid went down 8 pixels, found %v", v)
	}
	if v := f.x[54*f.w+80]; math.Abs(float64(v)) > 1 {
		t.Errorf("it did not go sideways, found %v", v)
	}
	if v := f.y[110*f.w+80]; math.Abs(float64(v)) > 2 {
		t.Errorf("the cheek moved by %v", v)
	}
	none := between(face(50), face(50)).picture(40, 30)
	if c := none.RGBAAt(20, 15); c != (color.RGBA{128, 128, 128, 255}) {
		t.Errorf("no way is %v", c)
	}
}
