package vision

import (
	"image"
	"math"
	"testing"
)

func TestOverLid(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	// an eye 0.2 of the width wide, upright and with the head tilted
	for _, tilt := range []float64{0, 0.5} {
		f := &Face{}
		at := func(x, y float64) Point { // around the middle, in heights
			return Point{0.5 + (x*math.Cos(tilt)-y*math.Sin(tilt))/2, 0.5 + x*math.Sin(tilt) + y*math.Cos(tilt)}
		}
		for i, p := range [6]Point{{-0.2, 0}, {0, -0.1}, {0.2, 0}, {0.1, 0.08}, {0, 0.1}, {-0.1, 0.08}} {
			f.Points[11+i] = at(p[0], p[1])
		}
		over := f.overLid(img, 0)
		for _, c := range []struct{ y, want float64 }{{-0.1, 0}, {-0.3, 0.5}, {0.1, -0.5}} {
			if got := over(at(0, c.y)); math.Abs(got-c.want) > 1e-6 {
				t.Errorf("tilt %v: %v is %.3f above the lid, want %.3f", tilt, c.y, got, c.want)
			}
		}
	}
}
