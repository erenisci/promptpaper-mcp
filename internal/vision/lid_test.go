package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// a drawn eye on skin: a dark lash line on top, a white, a blue iris, and
// hair of another color at the side
func drawnEye() (*image.RGBA, color.RGBA) {
	skin := color.RGBA{230, 180, 160, 255}
	img := image.NewRGBA(image.Rect(0, 0, 600, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 600; x++ {
			u, v := float64(x-300)/80, float64(y-200)/45
			c := skin
			switch d := u*u + v*v; {
			case x < 150:
				c = color.RGBA{250, 250, 255, 255}
			case d < 1 && math.Hypot(float64(x-300), float64(y-200)) < 34:
				c = color.RGBA{60, 110, 200, 255}
			case d < 1:
				c = color.RGBA{245, 245, 245, 255}
			case d < 1.45 && v < -0.1:
				c = color.RGBA{50, 25, 30, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img, skin
}

func TestLidIsSkin(t *testing.T) {
	img, skin := drawnEye()
	// an outline that misses the top third of the eye
	var line []Point
	for i := 0; i < 24; i++ {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, max(200+45*math.Sin(a), 188) / 400})
	}
	l, err := (&Engine{}).Lid(img, line, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, y0, _, _ := span(l.Outline)
	if y0 > 168.0/400 || y0 < 150.0/400 {
		t.Errorf("the outline starts at %.0f, the eye at 155", y0*400)
	}
	w, h := l.Skin.Rect.Dx(), l.Skin.Rect.Dy()
	for y := 0; y < h; y += 5 {
		for x := 0; x < w; x += 5 {
			p := l.Skin.RGBAAt(x, y)
			if l.Mask.A[y*w+x] > 0.5 && (absDiff(p.R, skin.R) > 12 || absDiff(p.B, skin.B) > 12) {
				t.Fatalf("the lid is %v at %d, %d, the skin %v", p, x, y, skin)
			}
		}
	}
	// the lashes are covered too, and their color is measured
	if v := l.Mask.At((0.5-l.Box[0])/(l.Box[2]-l.Box[0]), (150.0/400-l.Box[1])/(l.Box[3]-l.Box[1])); v < 0.9 {
		t.Errorf("the lashes stay when the eye is shut (%.2f)", v)
	}
	if l.Lash[1] > '4' || l.Thick < 0.04 || l.Thick > 0.08 {
		t.Errorf("lashes %s, %.3f thick", l.Lash, l.Thick)
	}
	if b := l.Image().Bounds(); b.Dx() != 2*w || b.Dy() != h {
		t.Errorf("picture %v for a lid of %dx%d", b, w, h)
	}
}

func absDiff(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }
