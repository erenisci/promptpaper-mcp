package vision

import (
	"image"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// The parts of a head the face map knows, as sets of the model's classes.
var (
	partSkin    = []int{1}
	partBrows   = []int{2, 3}
	partEyes    = []int{4, 5}
	partGlasses = []int{6}
	partEars    = []int{7, 8}
	partNose    = []int{10}
	partLips    = []int{11, 12, 13}
	partHair    = []int{17}
	partHat     = []int{18}
	// skin, eyes, ears, nose, lips, neck and clothes
	notHair = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
)

const (
	featureSide    = 512
	featureClasses = 19
)

// Features is a map of a head: how likely each place is skin, brow, eye,
// glasses, ear, nose, lips, hair or hat. The head stands upright in it,
// whatever its angle in the picture.
type Features struct {
	like [featureClasses]*Mask
	w, h float64 // size of the picture
	view upright
}

// upright is a square look at the picture, turned by an angle.
type upright struct {
	x, y, half, cos, sin float64 // center and half side in pixels
}

// place turns fractions of the view into pixels of the picture, find does the
// opposite.
func (u upright) place(fx, fy float64) (x, y float64) {
	a, b := (2*fx-1)*u.half, (2*fy-1)*u.half
	return u.x + a*u.cos - b*u.sin, u.y + a*u.sin + b*u.cos
}

func (u upright) find(x, y float64) (fx, fy float64) {
	a, b := (x-u.x)/u.half, (y-u.y)/u.half
	return (a*u.cos + b*u.sin + 1) / 2, (b*u.cos - a*u.sin + 1) / 2
}

// Features maps the head around a face. The map is nil when the model does
// not know such a face.
func (e *Engine) Features(img *image.RGBA, f *Face) (*Features, error) {
	W, H := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	a, b := f.Eyes[0], f.Eyes[1]
	angle := math.Atan2((b[1]-a[1])*H, (b[0]-a[0])*W)
	x, y := ((a[0]+b[0])/2+(f.Left[0]+f.Right[0])/2)/2*W, ((a[1]+b[1])/2+(f.Left[1]+f.Right[1])/2)/2*H
	m, err := e.mapHead(img, x, y, f.Width*W, angle)
	if err != nil {
		return nil, err
	}
	// Flat cartoon faces are beyond the model: eyes pass for hair and the
	// mouth for skin. It knows a face when it finds an eye or the mouth
	// where the face model has one.
	if m.At(partLips, f.Mouth) < 0.5 && m.Share(partEyes, f.eyeRing(m, 0)) < eyeSeen && m.Share(partEyes, f.eyeRing(m, 1)) < eyeSeen {
		return nil, nil
	}
	return m, nil
}

const eyeSeen = 0.12 // share of the middle of an eye the map must call eye

// eyeRing is the middle of an eye.
func (f *Face) eyeRing(m *Features, n int) []Point {
	return ellipse(f.Eyes[n], 0.8*f.EyeHalf[n], 0.45*f.EyeHalf[n]*m.w/m.h)
}

func (e *Engine) mapHead(img *image.RGBA, x, y, width, angle float64) (*Features, error) {
	s, err := e.session("features.onnx")
	if err != nil {
		return nil, err
	}
	out := &Features{w: float64(img.Rect.Dx()), h: float64(img.Rect.Dy())}
	// two looks, the head whole and the face closer: what a drawing hides
	// from one of them the other often sees
	var near *Features
	for _, half := range []float64{0.75, 0.95} {
		view := upright{x, y, half * width, math.Cos(angle), math.Sin(angle)}
		look := image.NewRGBA(image.Rect(0, 0, featureSide, featureSide))
		k := 2 * view.half / featureSide
		// from the picture to the look
		m := f64.Aff3{view.cos / k, view.sin / k, 0, -view.sin / k, view.cos / k, 0}
		m[2] = featureSide/2 - m[0]*x - m[1]*y
		m[5] = featureSide/2 - m[3]*x - m[4]*y
		// a head cut off by the edge goes on in the color of the edge: beside
		// black the model takes hair for background
		for i := 0; i < featureSide*featureSide; i++ {
			px, py := view.place((float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide)
			if qx, qy := min(max(px, 0), out.w-1), min(max(py, 0), out.h-1); qx != px || qy != py {
				look.SetRGBA(i%featureSide, i/featureSide, img.RGBAAt(img.Rect.Min.X+int(qx), img.Rect.Min.Y+int(qy)))
			}
		}
		draw.CatmullRom.Transform(look, m, img, img.Rect, draw.Over, nil)
		res, err := s.run([]tensor{{"input", []int64{1, 3, featureSide, featureSide}, planes(look, imageMean, imageStd)}}, []string{"output"})
		if err != nil {
			return nil, err
		}
		const n = featureSide * featureSide
		one := &Features{view: view}
		for c := range one.like {
			one.like[c] = &Mask{W: featureSide, H: featureSide, A: res[0].data[c*n : (c+1)*n]}
		}
		for i := 0; i < n; i++ {
			top, sum := float32(math.Inf(-1)), float32(0)
			for c := range one.like {
				top = max(top, one.like[c].A[i])
			}
			for c := range one.like {
				v := float32(math.Exp(float64(one.like[c].A[i] - top)))
				one.like[c].A[i] = v
				sum += v
			}
			for c := range one.like {
				one.like[c].A[i] /= sum
			}
		}
		if near == nil {
			near = one
			continue
		}
		out.view = view
		for c := range out.like {
			m := one.like[c]
			for i := range m.A {
				px, py := view.place((float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide)
				if fx, fy := near.view.find(px, py); fx > 0 && fy > 0 && fx < 1 && fy < 1 {
					m.A[i] = (m.A[i] + near.like[c].At(fx, fy)) / 2
				}
			}
			out.like[c] = m
		}
	}
	return out, nil
}

// At is how likely the place p of the picture belongs to one of the parts.
func (f *Features) At(parts []int, p Point) float32 {
	if f == nil {
		return 0
	}
	x, y := f.view.find(p[0]*f.w, p[1]*f.h)
	if x < 0 || y < 0 || x > 1 || y > 1 {
		return 0
	}
	v := float32(0)
	for _, c := range parts {
		v += f.like[c].At(x, y)
	}
	return v
}

// Outline traces parts of the head, in fractions of the picture.
func (f *Features) Outline(parts []int, max int) [][]Point {
	m := &Mask{W: featureSide, H: featureSide, A: make([]float32, featureSide*featureSide)}
	for i := range m.A {
		for _, c := range parts {
			m.A[i] += f.like[c].A[i]
		}
		// the look may reach past the edge of the picture
		x, y := f.view.place((float64(i%m.W)+0.5)/featureSide, (float64(i/m.W)+0.5)/featureSide)
		if x < 0 || y < 0 || x > f.w || y > f.h {
			m.A[i] = 0
		}
	}
	lines := Outlines(m, max)
	for _, l := range lines {
		for i, p := range l {
			x, y := f.view.place(p[0], p[1])
			l[i] = Point{round(x / f.w), round(y / f.h)}
		}
	}
	return lines
}

// fixed are the parts that must keep their shape when hair moves by them.
var fixed = [][]int{partBrows, partEyes, partGlasses, partEars, partNose, partLips}

// box is the part of the picture the map covers.
func (f *Features) box() Box {
	r := f.view.half * 0.9
	return Box{max(0, (f.view.x-r)/f.w), max(0, (f.view.y-r)/f.h), min(1, (f.view.x+r)/f.w), min(1, (f.view.y+r)/f.h)}
}

// Rigid reports whether p is on such a part, or closer to one than margin,
// in fractions of the picture's width.
func (f *Features) Rigid(p Point, margin float64) bool {
	if f == nil {
		return false
	}
	down := margin * f.w / f.h
	for _, q := range [5]Point{p, {p[0] - margin, p[1]}, {p[0] + margin, p[1]}, {p[0], p[1] - down}, {p[0], p[1] + down}} {
		for _, parts := range fixed {
			if f.At(parts, q) > 0.5 {
				return true
			}
		}
	}
	return false
}

// named are the parts that get a name effects can use.
var named = []struct {
	name  string
	parts []int
}{{"face", []int{1, 2, 3, 4, 5, 6, 10, 11, 12, 13}}, {"brows", partBrows}, {"glasses", partGlasses}, {"ears", partEars}, {"nose", partNose}, {"lips", partLips}}

// Areas outlines the parts of the head by name; parts that cannot be seen
// are left out.
func (f *Features) Areas() map[string]Area {
	out := map[string]Area{}
	for _, n := range named {
		if a, ok := f.area(n.parts); ok {
			out[n.name] = a
		}
	}
	return out
}

func (f *Features) area(parts []int) (Area, bool) {
	lines := f.Outline(parts, 4)
	if len(lines) == 0 {
		return Area{}, false
	}
	sure, n := 0.0, 0.0
	for i := 0; i < featureSide*featureSide; i++ {
		v := float32(0)
		for _, c := range parts {
			v += f.like[c].A[i]
		}
		if v > 0.5 {
			sure += float64(v)
			n++
		}
	}
	side := 2 * f.view.half
	return Area{Area: lines, Part: true, Quality: math.Round(100*sure/max(n, 1)) / 100, Cover: math.Round(1e4*n/featureSide/featureSide*side*side/f.w/f.h) / 1e4}, n > 60
}

// hair is where hair is the likeliest of all. The model is never very sure
// of drawn hair, so a fixed limit would miss most of it.
func (f *Features) hair() *Mask {
	m := &Mask{W: featureSide, H: featureSide, A: make([]float32, featureSide*featureSide)}
	own := f.like[partHair[0]].A
	for i := range m.A {
		x, y := f.view.place((float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide)
		if x < 0 || y < 0 || x >= f.w || y >= f.h {
			continue
		}
		m.A[i] = 1
		for c := range f.like {
			if f.like[c].A[i] > own[i] {
				m.A[i] = 0
				break
			}
		}
	}
	return m
}

// hairAt picks places well inside the hair, on both sides and on top.
func (f *Features) hairAt(hair *Mask) []Point {
	hair = &Mask{W: hair.W, H: hair.H, A: append([]float32(nil), hair.A...)}
	hair.shrink(4)
	var out []Point
	for _, goal := range [3]Point{{0.5, 0.15}, {0.12, 0.5}, {0.88, 0.5}} {
		best, near := Point{}, math.Inf(1)
		for i, v := range hair.A {
			x, y := (float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide
			px, py := f.view.place(x, y)
			if v < 0.7 {
				continue
			}
			if d := math.Hypot(x-goal[0], y-goal[1]); d < near {
				best, near = Point{px / f.w, py / f.h}, d
			}
		}
		if near < 0.45 {
			out = append(out, best)
		}
	}
	return out
}

// Hair outlines all the hair, also what hangs down out of the map's reach.
func (e *Engine) Hair(img *image.RGBA, f *Face, ft *Features) (Area, bool, error) {
	hair := ft.hair()
	at := ft.hairAt(hair)
	if len(at) == 0 {
		return Area{}, false, nil
	}
	m, q, err := e.Thing(img, at, []Point{f.Nose, f.Mouth, f.Chin}, nil)
	if err != nil {
		return Area{}, false, err
	}
	// both must see the same hair where the map looks
	both, either := 0.0, 0.0
	for i := 0; i < featureSide*featureSide; i += 7 {
		x, y := ft.view.place((float64(i%featureSide)+0.5)/featureSide, (float64(i/featureSide)+0.5)/featureSide)
		if x < 0 || y < 0 || x >= ft.w || y >= ft.h {
			continue
		}
		a, b := float64(m.At(x/ft.w, y/ft.h)), float64(hair.A[i])
		both += min(a, b)
		either += max(a, b)
	}
	if both < 0.4*either {
		return Area{}, false, nil
	}
	// glasses and what else sits on the face are no hair
	for i, v := range m.A {
		if p := (Point{(float64(i%m.W) + 0.5) / float64(m.W), (float64(i/m.W) + 0.5) / float64(m.H)}); v > 0 && ft.Rigid(p, 0) {
			m.A[i] = 0
		}
	}
	m.shrink(1)
	m.grow(1)
	return Area{Area: Outlines(m, 6), Holes: Holes(m, 6), Part: true, Quality: math.Round(100*min(q, both/either)) / 100, Cover: math.Round(m.Cover()*1000) / 1000}, true, nil
}

// Share is how much of an outline lies on parts of the head, 0 to 1.
func (f *Features) Share(parts []int, ring []Point) float64 {
	x0, y0, x1, y1 := span(ring)
	const n = 24
	on, all := 0.0, 0.0
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			p := Point{x0 + (x1-x0)*(float64(i)+0.5)/n, y0 + (y1-y0)*(float64(j)+0.5)/n}
			if contains(ring, p[0], p[1]) {
				all++
				if f.At(parts, p) > 0.5 {
					on++
				}
			}
		}
	}
	return on / max(all, 1)
}
