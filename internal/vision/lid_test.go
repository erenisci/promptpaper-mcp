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

// drawnRing is the outline of the drawn eye.
func drawnRing() []Point {
	var line []Point
	for i := range 24 {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, (200 + 45*math.Sin(a)) / 400})
	}
	return line
}

func absDiff(a, b uint8) int { return max(int(a), int(b)) - min(int(a), int(b)) }

// The lids of an animal cover the eye and carry the lashes along, so both must
// be told apart.
func TestLidTellsEyeFromLashes(t *testing.T) {
	img, skin := drawnEye()
	c, place := closeTo(img, drawnRing(), nil)
	m := c.whole()
	painted := image.NewRGBA(c.look.Rect)
	for i := range m.A {
		painted.SetRGBA(i%m.W, i/m.W, skin)
	}
	lash, hex, thick := c.lashes(m)
	eye := c.opening(m, painted, lash)
	at := func(m *Mask, x, y float64) float32 {
		a, b := place(0, 0), place(eyeSide, eyeSide)
		return m.At((x/600-a[0])/(b[0]-a[0]), (y/400-a[1])/(b[1]-a[1]))
	}
	for _, p := range [][2]float64{{300, 200}, {250, 200}, {350, 200}, {300, 235}, {300, 165}} {
		if v := at(eye, p[0], p[1]); v < 0.9 {
			t.Errorf("the eye at %v counts as %.2f eye", p, v)
		}
	}
	if at(eye, 300, 149) > 0.1 || at(m, 300, 149) < 0.9 {
		t.Errorf("the lash line counts as %.2f eye, %.2f of it is covered", at(eye, 300, 149), at(m, 300, 149))
	}
	if hex[1] > '4' || thick < 0.04 || thick > 0.08 {
		t.Errorf("lashes %s, %.3f thick", hex, thick)
	}
}

// A lock that hangs across the eye would be cut by the lid.
func TestLockAcrossTheEye(t *testing.T) {
	img, _ := drawnEye()
	if err := closable(img, drawnRing(), true, nil, nil); err != nil {
		t.Errorf("a free eye cannot be closed: %v", err)
	}
	for y := 0; y < 400; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(280+y/12+x, y, color.RGBA{90, 60, 50, 255})
		}
	}
	if err := closable(img, drawnRing(), true, nil, nil); err != errAcross {
		t.Errorf("the lock across the eye is missed: %v", err)
	}
}

func TestSkinIsTheFacesOwn(t *testing.T) {
	skin, hair, cloth := color.RGBA{248, 231, 197, 255}, color.RGBA{90, 120, 150, 255}, color.RGBA{170, 50, 50, 255}
	face := func(fringe, scarf bool) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, 1000, 800))
		for i := range 1000 * 800 {
			x, y, c := i%1000, i/1000, skin
			if fringe && y < 425 {
				c = hair
			}
			if scarf && y > 430 {
				if c = cloth; (x/6+y/6)%3 != 0 {
					c = color.RGBA{uint8(150 + (x*7+y*3)%60), uint8(40 + (x*5+y*11)%120), uint8(40 + (x*3+y*7)%90), 255}
				}
			}
			img.SetRGBA(x, y, c)
		}
		return img
	}
	f := drawnFace(0)
	rgb := func(c color.RGBA) [3]float64 { return [3]float64{float64(c.R), float64(c.G), float64(c.B)} }
	for _, c := range []struct {
		name          string
		fringe, scarf bool
		color         color.RGBA
		want          bool
	}{
		{"plain skin", false, false, skin, true},
		{"skin in shadow", false, false, color.RGBA{190, 165, 130, 255}, true},
		{"the iris", false, false, color.RGBA{60, 60, 70, 255}, false},
		{"skin under a fringe", true, false, skin, true},
		{"a scarf over the nose", false, true, cloth, false},
		{"skin over a scarf", false, true, skin, true},
	} {
		if got := f.skinned(face(c.fringe, c.scarf))(rgb(c.color)); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	img, _ := drawnEye()
	if err := closable(img, drawnRing(), true, nil, func([3]float64) bool { return false }); err != errNoSkin {
		t.Errorf("a lid of something else than skin must not be painted: %v", err)
	}
}

func TestFurOnTheLidIsReal(t *testing.T) {
	const side = 256
	striped := func(x, y int) uint8 { return uint8(120 + 20*((x/3)%2)) }
	look, painted := image.NewRGBA(image.Rect(0, 0, side, side)), image.NewRGBA(image.Rect(0, 0, side, side))
	m := &Mask{W: side, H: side, A: make([]float32, side*side)}
	for i := range side * side {
		x, y := i%side, i/side
		v := striped(x, y)
		look.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		g := uint8(130)
		if x%8 == 0 || y%8 == 0 { // the grid of the model
			g = 100
		}
		painted.SetRGBA(x, y, color.RGBA{g, g, g, 255})
		if math.Hypot(float64(x-128), float64(y-128)) < 50 {
			m.A[i] = 1
			look.SetRGBA(x, y, color.RGBA{240, 220, 40, 255})
		}
	}
	c := &closeEye{look: look}
	c.furry(painted, m)
	var rows, hairs float64
	for i := range 40 {
		a, b := painted.RGBAAt(120, 105+i), painted.RGBAAt(120, 106+i)
		rows = max(rows, float64(absDiff(a.R, b.R)))
		hairs += math.Abs(float64(painted.RGBAAt(110+i, 128).R) - float64(painted.RGBAAt(113+i, 128).R))
		if p := painted.RGBAAt(110+i, 128); absDiff(p.R, p.B) > 4 {
			t.Fatalf("the eye's color %v is on the lid", p)
		}
	}
	if rows > 5 || hairs/40 < 10 {
		t.Errorf("steps between rows %.0f, hairs %.1f", rows, hairs/40)
	}
}
