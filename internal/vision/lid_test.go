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
	l, err := (&Engine{}).Lid(img, line, false, false, nil, nil)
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

// The skin on a shaded face is not one color: the lid must meet it on every
// side without a step.
func TestLidMeetsShadedSkin(t *testing.T) {
	img, _ := drawnEye()
	shade := func(x, y int) color.RGBA {
		k := 1 - 0.35*float64(x)/600 - 0.1*float64(y)/400
		return color.RGBA{uint8(230 * k), uint8(180 * k), uint8(160 * k), 255}
	}
	for y := 0; y < 400; y++ {
		for x := 0; x < 600; x++ {
			if img.RGBAAt(x, y) == (color.RGBA{230, 180, 160, 255}) {
				img.SetRGBA(x, y, shade(x, y))
			}
		}
	}
	checkLid(t, img, shade, 9)
}

// A drawn blush right under the eye is not the color of the lid.
func TestLidIsNotBlush(t *testing.T) {
	img, skin := drawnEye()
	for y := 0; y < 400; y++ {
		for x := 0; x < 600; x++ {
			u, v := float64(x-300)/60, float64(y-272)/22
			if u*u+v*v < 1 && img.RGBAAt(x, y) == skin {
				img.SetRGBA(x, y, color.RGBA{240, 130, 130, 255})
			}
		}
	}
	checkLid(t, img, func(x, y int) color.RGBA {
		if y > 225 {
			return color.RGBA{}
		}
		return skin
	}, 14)
}

// checkLid closes the drawn eye and compares its lid with the skin that
// should be there; a transparent color is not checked.
func checkLid(t *testing.T, img *image.RGBA, want func(x, y int) color.RGBA, most int) {
	t.Helper()
	var line []Point
	for i := 0; i < 24; i++ {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, (200 + 45*math.Sin(a)) / 400})
	}
	l, err := (&Engine{}).Lid(img, line, false, true, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w, h := l.Skin.Rect.Dx(), l.Skin.Rect.Dy()
	for y := 0; y < h; y += 5 {
		for x := 0; x < w; x += 5 {
			if l.Mask.A[y*w+x] < 0.5 {
				continue
			}
			px := int((l.Box[0] + (l.Box[2]-l.Box[0])*(float64(x)+0.5)/float64(w)) * 600)
			py := int((l.Box[1] + (l.Box[3]-l.Box[1])*(float64(y)+0.5)/float64(h)) * 400)
			p, q := l.Skin.RGBAAt(x, y), want(px, py)
			if q.A > 0 && (int(absDiff(p.R, q.R)) > most || int(absDiff(p.G, q.G)) > most || int(absDiff(p.B, q.B)) > most) {
				t.Fatalf("the lid is %v at %d, %d, the skin there %v", p, px, py, q)
			}
		}
	}
}

// closed closes the drawn eye of img; at reads one of its masks at a pixel of
// the picture.
func closed(t *testing.T, img *image.RGBA) (l *Lid, at func(m *Mask, x, y float64) float64) {
	t.Helper()
	var line []Point
	for i := 0; i < 24; i++ {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, (200 + 45*math.Sin(a)) / 400})
	}
	l, err := (&Engine{}).Lid(img, line, false, true, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return l, func(m *Mask, x, y float64) float64 {
		return float64(m.At((x/600-l.Box[0])/(l.Box[2]-l.Box[0]), (y/400-l.Box[1])/(l.Box[3]-l.Box[1])))
	}
}

// The lids cover the eye and carry the lashes along, so both must be told
// apart, without a seam between them.
func TestLidTellsEyeFromLashes(t *testing.T) {
	img, _ := drawnEye()
	l, at := closed(t, img)
	for _, p := range [][2]float64{{300, 200}, {250, 200}, {350, 200}, {300, 235}} {
		if v := at(l.Eye, p[0], p[1]); v < 0.9 {
			t.Errorf("the eye at %v counts as %.2f eye", p, v)
		}
		if v := at(l.Lashes, p[0], p[1]); v > 0.1 {
			t.Errorf("the eye at %v counts as %.2f lash", p, v)
		}
	}
	if v := at(l.Lashes, 300, 150); v < 0.9 {
		t.Errorf("the lash line counts as %.2f lash", v)
	}
	if v := at(l.Eye, 300, 149); v > 0.1 {
		t.Errorf("the lash line counts as %.2f eye", v)
	}
	for y := 146.0; y < 200; y++ {
		if v := at(l.Eye, 300, y) + at(l.Lashes, 300, y); v < 0.95 {
			t.Errorf("a seam at row %.0f: eye and lashes are %.2f together", y, v)
		}
	}
}

// The fold over the lid does not hang from the lashes and stays.
func TestFoldStays(t *testing.T) {
	img, _ := drawnEye()
	for x := 240; x < 360; x++ {
		u := float64(x-300) / 80
		y := 200 - int(45*1.2*math.Sqrt(1.45-u*u)*1.02) - 5
		for d := 0; d < 3; d++ {
			img.SetRGBA(x, y+d, color.RGBA{70, 40, 45, 255})
		}
	}
	l, at := closed(t, img)
	if v := at(l.Mask, 300, 132); v > 0.5 {
		t.Errorf("the lid takes the fold along (%.2f)", v)
	}
}

// A lock that hangs across the eye would be cut by the lid.
func TestLockAcrossTheEye(t *testing.T) {
	img, _ := drawnEye()
	if l, _ := closed(t, img); l.Across {
		t.Error("a lock is seen where there is none")
	}
	for y := 0; y < 400; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(280+y/12+x, y, color.RGBA{90, 60, 50, 255})
		}
	}
	if l, _ := closed(t, img); !l.Across {
		t.Error("the lock across the eye is missed")
	}
}

// Drawn eyes have upright strokes at their sides, which the lids must reach
// over; a wing at the corner is not one of them.
func TestLidReachesOverTheSides(t *testing.T) {
	img, _ := drawnEye()
	for y := 170; y < 232; y++ {
		for x := 380; x < 390; x++ {
			img.SetRGBA(x, y, color.RGBA{50, 25, 30, 255})
		}
	}
	for x := 200; x < 220; x++ {
		for y := 196; y < 200; y++ {
			img.SetRGBA(x, y, color.RGBA{50, 25, 30, 255})
		}
	}
	l, _ := closed(t, img)
	x0, _, x1, _ := span(l.Outline)
	if x1*600 < 386 {
		t.Errorf("the lids end at %.0f, the outline of the eye at 390", x1*600)
	}
	if x0*600 < 212 {
		t.Errorf("the lids start at %.0f, on the wing", x0*600)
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
	var line []Point
	for i := range 24 {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, (200 + 45*math.Sin(a)) / 400})
	}
	if _, err := (&Engine{}).Lid(img, line, false, true, nil, func([3]float64) bool { return false }); err == nil {
		t.Error("a lid of something else than skin must not be painted")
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

// A hat throws a shadow over the brow, as dark as the lashes and right on
// them. The lid must not carry it down.
func TestShadowOfAHatStays(t *testing.T) {
	img, _ := drawnEye()
	for y := 60; y < 150; y++ {
		for x := 200; x < 400; x++ {
			img.SetRGBA(x, y, color.RGBA{95, 70, 75, 255})
		}
	}
	l, at := closed(t, img)
	if v := at(l.Mask, 300, 100); v > 0.2 {
		t.Errorf("the shadow goes down with the lid (%.2f)", v)
	}
	if v := at(l.Mask, 300, 152); v < 0.6 {
		t.Errorf("the lashes stay (%.2f)", v)
	}
}
