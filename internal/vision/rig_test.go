package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

const wide = 16.0 / 9

// girl is a drawn person: a head with headphones, a neck, shoulders and a body
// that leaves the picture at the bottom.
func girl() (*Mask, neck) {
	m := &Mask{W: 640, H: 360, A: make([]float32, 640*360)}
	for i := range m.A {
		x, y := (float64(i%640)+0.5)/640*wide, (float64(i/640)+0.5)/360
		dx := math.Abs(x - 0.9)
		switch {
		case math.Hypot(dx/0.13, (y-0.3)/0.17) < 1, // head
			math.Hypot((dx-0.15)/0.04, (y-0.3)/0.07) < 1, // headphones
			dx < 0.05 && y > 0.4 && y < 0.6,              // neck
			y > 0.55 && dx < 0.12+min(0.18, 1.2*(y-0.55)):
			m.A[i] = 1
		}
	}
	return m, neck{chin: Point{0.9, 0.46}, down: Point{0, 1}, size: 0.3}
}

func seen(m *Mask, x, y float64) float64 { return float64(m.At(x/wide, y)) }

func TestHeadIsOnePiece(t *testing.T) {
	m, n := girl()
	r := newRig(m, wide, true)
	w := r.head(n)
	for name, p := range map[string]Point{"face": {0.9, 0.3}, "top": {0.9, 0.16}, "left phone": {0.735, 0.3}, "right phone": {1.065, 0.3}, "cheek": {0.98, 0.35}} {
		if v := seen(w, p[0], p[1]); v < 0.99 {
			t.Errorf("%s moves by %.2f of the head", name, v)
		}
	}
	for name, p := range map[string]Point{"left shoulder": {0.7, 0.72}, "right shoulder": {1.1, 0.72}, "chest": {0.9, 0.8}} {
		if v := seen(w, p[0], p[1]); v > 0.02 {
			t.Errorf("%s moves by %.2f with the head", name, v)
		}
	}
	if s := r.strain(w, Point{0.9, 0.55}); s <= 0 || math.IsNaN(s) || math.IsInf(s, 0) {
		t.Errorf("strain %v", s)
	}
}

func TestHangingHairPassesOver(t *testing.T) {
	m, n := girl()
	// a long lock beside the neck, down to the waist
	lock := func(p Point) bool { x := p[0] * wide; return x > 0.75 && x < 0.83 && p[1] > 0.3 && p[1] < 0.9 }
	n.hair = lock
	for i := range m.A {
		if lock(Point{(float64(i%m.W) + 0.5) / float64(m.W), (float64(i/m.W) + 0.5) / float64(m.H)}) {
			m.A[i] = 1
		}
	}
	w := newRig(m, wide, true).head(n)
	last := 1.01
	for y := 0.35; y < 0.86; y += 0.02 {
		v := seen(w, 0.79, y)
		if v > last+0.02 || last-v > 0.35 {
			t.Errorf("the lock jumps from %.2f to %.2f at %.2f", last, v, y)
		}
		last = v
	}
	if last > 0.1 {
		t.Errorf("the tip on the chest moves by %.2f", last)
	}
}

func TestBackBehindAnAnimalStays(t *testing.T) {
	// a head in front of a wide body of the same height, antlers on top
	m := &Mask{W: 640, H: 360, A: make([]float32, 640*360)}
	for i := range m.A {
		x, y := (float64(i%640)+0.5)/640*wide, (float64(i/640)+0.5)/360
		if math.Hypot((x-1.2)/0.1, (y-0.45)/0.12) < 1 || x > 0.3 && x < 1.15 && y > 0.4 && y < 0.75 || math.Abs(x-1.15) < 0.008 && y > 0.1 && y < 0.45 {
			m.A[i] = 1
		}
	}
	w := newRig(m, wide, true).head(neck{chin: Point{1.2, 0.5}, down: Point{-0.6, 0.8}, size: 0.22, animal: true, joint: 0.6})
	if v := seen(w, 1.2, 0.45); v < 0.99 {
		t.Errorf("the head moves by %.2f", v)
	}
	if v := seen(w, 1.15, 0.14); v < 0.9 {
		t.Errorf("the antler's tip moves by %.2f of the head", v)
	}
	if v := seen(w, 0.6, 0.5); v > 0.03 {
		t.Errorf("the back moves by %.2f", v)
	}
}

func TestBreathLiftsTheHeadWithTheShoulders(t *testing.T) {
	m, n := girl()
	r := newRig(m, wide, true)
	up, side, lift := r.lift([]neck{n})
	if lift < 0.003 || lift > 0.012 {
		t.Errorf("lift %v", lift)
	}
	head, shoulder := seen(up, 0.9, 0.3), seen(up, 0.8, 0.62)
	if head < 0.5 || math.Abs(head-shoulder) > 0.25*head {
		t.Errorf("head %.2f, shoulder %.2f", head, shoulder)
	}
	if v := seen(up, 0.9, 0.99); math.Abs(v) > 0.05 {
		t.Errorf("the picture's edge moves by %.2f", v)
	}
	if l, r := seen(side, 0.75, 0.75), seen(side, 1.05, 0.75); l*r >= 0 {
		t.Errorf("the chest does not widen: %.2f and %.2f", l, r)
	}
	if v := seen(up, 0.3, 0.5); math.Abs(v) > 0.01 {
		t.Errorf("the background moves by %.2f", v)
	}
}

func TestBreathKeepsTheFeetDown(t *testing.T) {
	// a drawing with a head as tall as its body
	m := &Mask{W: 360, H: 360, A: make([]float32, 360*360)}
	for i := range m.A {
		x, y := (float64(i%360)+0.5)/360, (float64(i/360)+0.5)/360
		if math.Hypot(x-0.5, y-0.35) < 0.2 || math.Abs(x-0.5) < 0.08 && y > 0.5 && y < 0.9 {
			m.A[i] = 1
		}
	}
	up, _, _ := newRig(m, 1, true).lift([]neck{{chin: Point{0.5, 0.54}, down: Point{0, 1}, size: 0.38}})
	if head, feet := up.At(0.5, 0.35), up.At(0.5, 0.88); head < 0.2 || feet > 0.05 {
		t.Errorf("head %.2f, feet %.2f", head, feet)
	}
}

func TestShoulderDoesNotSwingWithALock(t *testing.T) {
	m, _ := girl()
	r := newRig(m, wide, true)
	lock := func(p Point) bool { x := p[0] * wide; return x > 1.0 && x < 1.06 && p[1] > 0.45 && p[1] < 0.85 }
	const size = 0.03
	w, most := r.strand(lock, size)
	if most <= 0 || most > 1 {
		t.Errorf("most %v", most)
	}
	if v := seen(w, 0.9, 0.75); v > 0.01 {
		t.Errorf("the chest swings by %.2f", v)
	}
	// nothing is stretched more than the limit
	for y := 1; y < w.H; y++ {
		for x := 1; x < w.W; x++ {
			i := y*w.W + x
			step := max(math.Abs(float64(w.A[i]-w.A[i-1])), math.Abs(float64(w.A[i]-w.A[i-w.W])))
			on := r.in[i] && r.in[i-1] && r.in[i-w.W]
			if s := step * size / (wide / rigWide); on && s > 1.1*maxStrain {
				t.Fatalf("stretched by %.2f at %d, %d", s, x, y)
			}
		}
	}
}

// streaked paints hair: locks of light and shade.
func streaked(x int, c color.RGBA) color.RGBA {
	f := 0.8 + 0.25*math.Sin(float64(x)*0.9)
	return color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), 255}
}

func TestHairIsFollowedOverAJacket(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 800, 800))
	hair := func(x, y int) bool { return x > 260 && x < 380 && y > 60 && y < 700 }
	for y := range 800 {
		for x := range 800 {
			c := color.RGBA{70, 80, 95, 255} // a smooth jacket
			if y < 300 {
				c = color.RGBA{235, 200, 180, 255} // skin
			}
			if hair(x, y) {
				c = streaked(x, color.RGBA{190, 150, 110, 255})
			}
			img.SetRGBA(x, y, c)
		}
	}
	all := &Mask{W: 1, H: 1, A: []float32{1}}
	shown := func(p Point) bool { return p[0] > 0.36 && p[0] < 0.44 && p[1] > 0.1 && p[1] < 0.35 }
	m, sure := followHair(img, all, nil, shown)
	if !sure {
		t.Fatal("the hair was not found again")
	}
	for name, p := range map[string]Point{"root": {0.4, 0.15}, "tip": {0.4, 0.83}} {
		if m.At(p[0], p[1]) < 0.5 {
			t.Errorf("the %s is missing", name)
		}
	}
	for name, p := range map[string]Point{"jacket": {0.65, 0.7}, "skin": {0.65, 0.2}, "jacket beside it": {0.54, 0.7}} {
		if m.At(p[0], p[1]) > 0.5 {
			t.Errorf("the %s counts as hair", name)
		}
	}
	if m, sure := followHair(img, all, nil, func(Point) bool { return false }); m != nil || sure {
		t.Error("hair without anything to learn from")
	}
}

func TestHeadsKeepToThemselves(t *testing.T) {
	// two people side by side, the second with a wide hat
	m := &Mask{W: 640, H: 360, A: make([]float32, 640*360)}
	for i := range m.A {
		x, y := (float64(i%640)+0.5)/640*wide, (float64(i/640)+0.5)/360
		for _, c := range []float64{0.7, 1.1} {
			if math.Hypot((x-c)/0.1, (y-0.4)/0.13) < 1 || math.Abs(x-c) < 0.15 && y > 0.6 {
				m.A[i] = 1
			}
		}
		if math.Abs(x-1.1) < 0.24 && math.Abs(y-0.28) < 0.03 || math.Abs(x-1.1) < 0.09 && y > 0.05 && y < 0.3 {
			m.A[i] = 1
		}
	}
	a := neck{chin: Point{0.7, 0.53}, down: Point{0, 1}, size: 0.22}
	b := neck{chin: Point{1.1, 0.53}, down: Point{0, 1}, size: 0.22}
	r := newRig(m, wide, true)
	a.others, b.others = []neck{b}, []neck{a}
	if w := r.head(a); seen(w, 0.7, 0.4) < 0.99 || seen(w, 1.1, 0.4) > 0.01 || seen(w, 1.1, 0.12) > 0.05 {
		t.Errorf("first head: own %.2f, other face %.2f, other hat %.2f", seen(w, 0.7, 0.4), seen(w, 1.1, 0.4), seen(w, 1.1, 0.12))
	}
	if w := r.head(b); seen(w, 1.1, 0.1) < 0.99 || seen(w, 1.3, 0.28) < 0.9 || seen(w, 0.7, 0.4) > 0.01 {
		t.Errorf("second head: hat %.2f, brim %.2f, other face %.2f", seen(w, 1.1, 0.1), seen(w, 1.3, 0.28), seen(w, 0.7, 0.4))
	}
}

func TestMuzzleGoesWithTheHead(t *testing.T) {
	// a horse that grazes: the neck comes from above, the nose is far below
	m := &Mask{W: 640, H: 360, A: make([]float32, 640*360)}
	for i := range m.A {
		x, y := (float64(i%640)+0.5)/640*wide, (float64(i/640)+0.5)/360
		if math.Hypot((x-1)/0.1, (y-0.5)/0.34) < 1 || x > 0.2 && x < 1 && y < 0.3 {
			m.A[i] = 1
		}
	}
	w := newRig(m, wide, true).head(neck{chin: Point{0.95, 0.35}, down: Point{-0.5, -0.87}, size: 0.25, animal: true, joint: 0.3})
	if nose, back := seen(w, 1, 0.8), seen(w, 0.35, 0.15); nose < 0.99 || back > 0.02 {
		t.Errorf("nose %.2f, back %.2f", nose, back)
	}
}

func TestOrderlyFaces(t *testing.T) {
	f := drawnFace(0)
	if !f.orderly(1.25) {
		t.Error("a drawn face is in order")
	}
	if !drawnFace(0.6).orderly(1.25) {
		t.Error("so is a tilted one")
	}
	mixed := *f
	mixed.Chin, mixed.Brow = f.Brow, f.Nose
	if mixed.orderly(1.25) {
		t.Error("a chin above the brow is no face")
	}
	side := *f
	side.Eyes[0], side.Eyes[1] = f.Eyes[1], f.Eyes[0]
	if side.orderly(1.25) {
		t.Error("nor are eyes that changed places")
	}
	p := plainFace(Point{0.5, 0.4}, 0.2, 1.5)
	if p.Chin[1] <= p.Nose[1] || p.Brow[1] >= p.Nose[1] || p.EyeHalf[0] != 0 {
		t.Errorf("%+v", p)
	}
}
