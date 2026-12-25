package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// blink closes the drawn eye of img. at reads the picture as it looks after
// a step at a pixel, 0 being the picture itself.
func blink(img *image.RGBA, keep func(p Point) bool, hair func(p Point) float32) (l *Lid, at func(step int, x, y float64) color.RGBA) {
	l = (&Engine{}).inked(img, drawnRing(), 0, true, keep, hair).lid(false, 600, 400)
	return l, func(step int, x, y float64) color.RGBA {
		was := img.RGBAAt(int(x), int(y))
		u, v := (x/600-l.Box[0])/(l.Box[2]-l.Box[0]), (y/400-l.Box[1])/(l.Box[3]-l.Box[1])
		if step == 0 || u < 0 || v < 0 || u >= 1 || v >= 1 {
			return was
		}
		a, p := float64(l.Mask.At(u, v)), l.Steps[step-1].RGBAAt(int(u*float64(l.Mask.W)), int(v*float64(l.Mask.H)))
		mix := func(a0, b0 uint8) uint8 { return uint8((1-a)*float64(a0) + a*float64(b0) + 0.5) }
		return color.RGBA{mix(was.R, p.R), mix(was.G, p.G), mix(was.B, p.B), 255}
	}
}

func dark(c color.RGBA) bool { return int(c.R)+int(c.G)+int(c.B) < 330 }

// lines counts the dark lines a column has between two rows, and tells where
// the last one is.
func lines(at func(x, y float64) color.RGBA, x, from, to float64) (n int, last float64) {
	was := false
	for y := from; y < to; y++ {
		is := dark(at(x, y))
		if is && !was {
			n, last = n+1, y
		}
		was = is
	}
	return n, last
}

func TestDrawnEyeShuts(t *testing.T) {
	t.Parallel()
	img, skin := drawnEye()
	l, at := blink(img, nil, nil)
	if len(l.Steps) != drawnSteps || len(l.Ways) != drawnSteps {
		t.Fatalf("%d steps, %d ways", len(l.Steps), len(l.Ways))
	}
	size := l.Mask.Image().Bounds()
	for i, s := range l.Steps {
		if s.Rect.Dx() != size.Dx() || s.Rect.Dy() != size.Dy() {
			t.Fatalf("step %d is %v, the mask %v", i, s.Rect, size)
		}
	}
	if b := l.Image().Bounds(); b.Dx() != (drawnSteps+1)*size.Dx() || b.Dy() != 2*size.Dy() {
		t.Errorf("the strip is %v", b)
	}
	// one line comes down, never back up, and ends on the lower half
	before := 0.0
	for s := 1; s <= drawnSteps; s++ {
		n, y := lines(func(x, y float64) color.RGBA { return at(s, x, y) }, 262, 100, 290)
		if s == drawnSteps && n != 1 {
			t.Errorf("%d lines on the shut eye", n)
		}
		if first, _ := firstDark(at, s, 262); first < before-1 {
			t.Errorf("the lid goes up at step %d: %.0f after %.0f", s, first, before)
		} else {
			before = first
		}
		if s == drawnSteps && (y < 200 || y > 260) {
			t.Errorf("the eye shuts at row %.0f", y)
		}
	}
	// nothing of the eye or of its lashes is left above the line
	for y := 120.0; y < 200; y += 4 {
		for x := 230.0; x <= 370; x += 10 {
			if p := at(drawnSteps, x, y); absDiff(p.R, skin.R) > 14 || absDiff(p.G, skin.G) > 14 || absDiff(p.B, skin.B) > 14 {
				t.Fatalf("the lid is %v at %.0f, %.0f, the skin %v", p, x, y, skin)
			}
		}
	}
	for i, v := range l.Mask.A {
		if x, y := i%l.Mask.W, i/l.Mask.W; (x == 0 || y == 0 || x == l.Mask.W-1 || y == l.Mask.H-1) && v > 0 {
			t.Fatalf("the tile shows at its edge (%.2f at %d, %d)", v, x, y)
		}
	}
}

func firstDark(at func(step int, x, y float64) color.RGBA, step int, x float64) (float64, bool) {
	for y := 100.0; y < 290; y++ {
		if dark(at(step, x, y)) {
			return y, true
		}
	}
	return math.NaN(), false
}

// Hair beside the eye is as dark as the lashes. The map of the head knows it,
// and it must not be wiped off with them.
func TestDrawnLidLeavesHair(t *testing.T) {
	t.Parallel()
	img, _ := drawnEye()
	for y := range 400 {
		for x := 412; x < 470; x++ {
			img.SetRGBA(x, y, color.RGBA{50, 25, 30, 255})
		}
	}
	_, at := blink(img, nil, func(p Point) float32 {
		if p[0]*600 >= 410 {
			return 1
		}
		return 0
	})
	for y := 120.0; y < 280; y += 5 {
		if p := at(drawnSteps, 425, y); !dark(p) {
			t.Fatalf("the hair at row %.0f became %v", y, p)
		}
	}
}

func TestDrawnLidKeepsOffTheBrow(t *testing.T) {
	t.Parallel()
	img, _ := drawnEye()
	for y := 112; y < 124; y++ {
		for x := 220; x < 380; x++ {
			img.SetRGBA(x, y, color.RGBA{50, 25, 30, 255})
		}
	}
	_, at := blink(img, func(p Point) bool { return p[1] < 128.0/400 }, nil)
	for x := 225.0; x < 375; x += 5 {
		if p := at(drawnSteps, x, 118); !dark(p) {
			t.Fatalf("the brow at %.0f became %v", x, p)
		}
	}
}
