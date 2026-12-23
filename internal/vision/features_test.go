package vision

import (
	"image"
	"math"
	"testing"
)

// drawnFace is a face in a 1000 x 800 picture, turned by an angle around the
// place between its eyes, as the face model would give it.
func drawnFace(angle float64) *Face {
	at := func(x, y float64) Point {
		c, s := math.Cos(angle), math.Sin(angle)
		return Point{(500 + x*c - y*s) / 1000, (400 + x*s + y*c) / 800}
	}
	f := &Face{Width: 0.3, Left: at(-150, 20), Right: at(150, 20), Brow: at(0, -50), Chin: at(0, 200), Mouth: at(0, 120), Nose: at(0, 70)}
	for n, x := range [2]float64{-70, 70} {
		f.Eyes[n], f.EyeHalf[n] = at(x, 0), 0.04
		for i, p := range [3]Point{{x - 45, -55}, {x, -65}, {x + 45, -55}} {
			f.Points[5+3*n+i] = at(p[0], p[1])
		}
		for i, p := range [6]Point{{x - 40, 0}, {x, -20}, {x + 40, 0}, {x - 20, 18}, {x, 20}, {x + 20, 18}} {
			f.Points[11+6*n+i] = at(p[0], p[1])
			f.Sure[11+6*n+i] = 0.9
		}
	}
	return f
}

// flat is a map of the whole 1000 x 800 picture that sees nothing.
func flat() *Features {
	ft := &Features{w: 1000, h: 800, view: upright{500, 400, 500, 1, 0}}
	for c := range ft.like {
		ft.like[c] = &Mask{W: featureSide, H: featureSide, A: make([]float32, featureSide*featureSide)}
	}
	return ft
}

// paint says that a box of the picture, in pixels, is one part.
func (f *Features) paint(part int, x0, y0, x1, y1 float64) *Features {
	for i := range f.like[part].A {
		x, y := f.view.place((float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide)
		if x > x0 && x < x1 && y > y0 && y < y1 {
			for c := range f.like {
				f.like[c].A[i] = 0
			}
			f.like[part].A[i] = 1
		}
	}
	return f
}

func TestUprightGoesBothWays(t *testing.T) {
	u := upright{300, 200, 150, math.Cos(0.6), math.Sin(0.6)}
	x, y := u.place(0.2, 0.9)
	if fx, fy := u.find(x, y); math.Abs(fx-0.2)+math.Abs(fy-0.9) > 1e-9 {
		t.Errorf("found %.3f, %.3f", fx, fy)
	}
}

func TestKeepGuardsTheBrow(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1000, 800))
	for _, angle := range []float64{0, 0.5, -0.7} {
		f := drawnFace(angle)
		for n := range f.Eyes {
			keep := f.Keep(img, nil, n)
			for _, p := range f.Points[5+3*n : 8+3*n] {
				if !keep(p) {
					t.Errorf("turned by %.1f, the lid of eye %d may cover the brow at %v", angle, n, p)
				}
			}
			for _, p := range append([]Point{f.Eyes[n]}, f.Points[11+6*n:17+6*n]...) {
				if keep(p) {
					t.Errorf("turned by %.1f, eye %d is taken for its brow at %v", angle, n, p)
				}
			}
		}
	}
	// a brow the map sees counts wherever the points are
	keep := drawnFace(0).Keep(img, flat().paint(2, 380, 370, 480, 380), 0)
	if !keep(Point{0.43, 375.0 / 800}) || keep(Point{0.43, 0.5}) {
		t.Error("the brow on the map is not kept")
	}
}

func TestCoveredEyes(t *testing.T) {
	f := drawnFace(0)
	eye := func(part int) *Features { return flat().paint(1, 0, 0, 1000, 800).paint(part, 380, 370, 480, 430) }
	for _, c := range []struct {
		ft   *Features
		want string
	}{{nil, ""}, {eye(4), ""}, {eye(1), ""}, {eye(6), "glasses"}, {eye(17), "hair"}, {eye(18), "hair"}} {
		if got := f.Covered(c.ft, 0); got != c.want {
			t.Errorf("covered by %q, want %q", got, c.want)
		}
	}
}

func TestShutAndUnclearEyes(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1000, 800))
	f := drawnFace(0.4)
	if f.Shut(img, 0) || f.Unclear(nil, 0) {
		t.Error("an open eye is taken for a shut or unclear one")
	}
	for i := 11; i < 17; i++ { // all on the line between the corners
		k := float64(i-11) / 5
		f.Points[i] = Point{f.Points[11][0]*(1-k) + f.Points[16][0]*k, f.Points[11][1]*(1-k) + f.Points[16][1]*k}
		f.Sure[i+6] = 0.6
	}
	if !f.Shut(img, 0) {
		t.Error("a shut eye would blink")
	}
	if !f.Unclear(nil, 1) || f.Unclear(flat(), 1) {
		t.Error("an unsure eye counts only when the map does not know the face either")
	}
}

func TestPartsGetNamesAndStayStill(t *testing.T) {
	ft := flat().paint(1, 350, 300, 650, 600).paint(11, 450, 500, 550, 520).paint(13, 450, 520, 550, 540)
	areas := ft.Areas()
	if len(areas) != 2 || !areas["lips"].Part {
		t.Fatalf("areas %v, want the face and the lips", areas)
	}
	x0, y0, x1, y1 := span(areas["lips"].Area[0])
	if math.Abs(x0-0.45)+math.Abs(x1-0.55) > 0.01 || math.Abs(y0-500.0/800)+math.Abs(y1-540.0/800) > 0.01 {
		t.Errorf("the lips are at %.3f %.3f %.3f %.3f", x0, y0, x1, y1)
	}
	if !ft.Rigid(Point{0.44, 0.65}, 0.02) || ft.Rigid(Point{0.4, 0.65}, 0.02) || (*Features)(nil).Rigid(Point{0.5, 0.5}, 0.02) {
		t.Error("hair must keep off the lips, and only off them")
	}
}

func TestLidKeepsOffTheBrow(t *testing.T) {
	img, _ := drawnEye()
	var line []Point
	for i := 0; i < 24; i++ {
		a := float64(i) * math.Pi / 12
		line = append(line, Point{(300 + 80*math.Cos(a)) / 600, (200 + 45*math.Sin(a)) / 400})
	}
	// the brow sits right on the lashes
	keep := func(p Point) bool { return p[1] < 152.0/400 }
	l, err := (&Engine{}).Lid(img, line, false, true, keep, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range l.Mask.A {
		y := l.Box[1] + (l.Box[3]-l.Box[1])*(float64(i/l.Mask.W)+0.5)/float64(l.Mask.H)
		if v > 0.01 && y < 151.0/400 {
			t.Fatalf("the lid covers the brow (%.2f at %.0f)", v, y*400)
		}
	}
	if len(l.Outline) != len(line) {
		t.Error("a sure outline was changed")
	}
}
