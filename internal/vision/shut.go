package vision

import (
	"errors"
	"image"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// How far the eyes are shut in the steps of a blink. The model draws each of
// them, which takes it about 5 seconds; the engine slides from one to the next.
// The first is the smallest, as the picture also gets a little softer there.
var blinkSteps = []float64{0.12, 0.27, 0.44, 0.62, 0.81, 1}

const (
	openWide   = 0.35
	shutSide   = 512 // the square the model draws
	shutPoints = 21
	// Real and realistically painted eyes are lower than this part of the way
	// from the eyes to the mouth (0.29 at most on 4 of them), drawn ones with
	// large eyes higher (0.30 and more on 6). On those the model leaves a
	// blur where the eye was.
	maxEyeHeight = 0.29
	// Shown its own picture of the shut eyes, the model must see them shut:
	// the change it reads there against the one it was asked for, as a
	// cosine. It was 0.83 to 0.92 where the lids looked real, 0.44 and less
	// on low drawn eyes.
	minShut = 0.7
	// Of one eye at a time: how much of it may still look as when it was open.
	// It was 0.04 to 0.11 where the eye was shut, 0.24 on one that the model
	// left half open.
	maxOpen = 0.17
)

// errDrawn means that the model cannot close such eyes; painted lids can.
var errDrawn = errors.New("the eyes are drawn, not real")

// shutPlace turns a pixel of the model's square into one of the picture.
type shutPlace [6]float64

func (a shutPlace) at(x, y float64) (float64, float64) {
	return a[0]*x + a[1]*y + a[2], a[3]*x + a[4]*y + a[5]
}

func (a shutPlace) inverse() shutPlace {
	d := a[0]*a[4] - a[1]*a[3]
	i := shutPlace{a[4] / d, -a[1] / d, 0, -a[3] / d, a[0] / d, 0}
	i[2], i[5] = -(i[0]*a[2] + i[1]*a[5]), -(i[3]*a[2] + i[4]*a[5])
	return i
}

// placeFace is an upright square of n pixels around a face with its eyes and
// mouth (in pixels) in its middle, spread times as wide as the way from the
// eyes to the mouth, which it returns as well.
func placeFace(left, right, mouth [2]float64, n int, spread float64) (shutPlace, float64) {
	vx, vy := right[0]-left[0], right[1]-left[1]
	if vx < 0 {
		vx, vy = -vx, -vy
	}
	long := math.Hypot(vx, vy)
	ux, uy := vx/long, vy/long // along the eyes; down the face is (-uy, ux)
	ex, ey := (left[0]+right[0])/2, (left[1]+right[1])/2
	down := math.Abs(-(mouth[0]-ex)*uy + (mouth[1]-ey)*ux)
	side, mid := spread*down, 0.34*down
	cx, cy := ex-uy*mid, ey+ux*mid
	k := side / float64(n)
	return shutPlace{ux * k, -uy * k, cx - (ux-uy)*side/2, uy * k, ux * k, cy - (uy+ux)*side/2}, down
}

// pose is what the motion model reads from a face.
type pose struct {
	expression, points [shutPoints * 3]float32 // points: where they lie in the picture
	scale              float32
}

func degrees(bins []float32) float64 {
	top, sum, at := bins[0], 0.0, 0.0
	for _, v := range bins {
		top = max(top, v)
	}
	for i, v := range bins {
		w := math.Exp(float64(v - top))
		sum, at = sum+w, at+w*float64(i)
	}
	return at/sum*3 - 97.5
}

// turned is the rotation for a head's pitch, yaw and roll, to be applied to
// points written as rows.
func turned(pitch, yaw, roll float64) (r [3][3]float64) {
	const rad = math.Pi / 180
	sx, cx := math.Sincos(pitch * rad)
	sy, cy := math.Sincos(yaw * rad)
	sz, cz := math.Sincos(roll * rad)
	m := [3][3]float64{ // roll * yaw * pitch
		{cz * cy, cz*sy*sx - sz*cx, cz*sy*cx + sz*sx},
		{sz * cy, sz*sy*sx + cz*cx, sz*sy*cx - cz*sx},
		{-sy, cy * sx, cy * cx},
	}
	for i := range 3 {
		for j := range 3 {
			r[i][j] = m[j][i]
		}
	}
	return r
}

func (e *Engine) pose(face []float32) (*pose, error) {
	s, err := e.session("eyes-motion.onnx")
	if err != nil {
		return nil, err
	}
	out, err := s.run([]tensor{{"img", []int64{1, 3, 256, 256}, face}}, []string{"pitch", "yaw", "roll", "t", "exp", "scale", "kp"})
	if err != nil {
		return nil, err
	}
	if len(out[4].data) != shutPoints*3 || len(out[6].data) != shutPoints*3 || len(out[3].data) != 3 {
		return nil, errors.New("the eye model answered in an unknown form")
	}
	p := &pose{scale: out[5].data[0]}
	r := turned(degrees(out[0].data), degrees(out[1].data), degrees(out[2].data))
	t := [3]float32{out[3].data[0], out[3].data[1], 0}
	copy(p.expression[:], out[4].data)
	for i := range shutPoints {
		kp := out[6].data[3*i:]
		for c := range 3 {
			v := float64(kp[0])*r[0][c] + float64(kp[1])*r[1][c] + float64(kp[2])*r[2][c]
			p.points[3*i+c] = p.scale*(float32(v)+p.expression[3*i+c]) + t[c]
		}
	}
	return p, nil
}

// closer is how the points move when the eyes close from openWide to open.
func (e *Engine) closer(p *pose, open float32) ([]float32, error) {
	s, err := e.session("eyes-close.onnx")
	if err != nil {
		return nil, err
	}
	out, err := s.run([]tensor{{"input", []int64{1, shutPoints*3 + 3}, append(append([]float32(nil), p.points[:]...), openWide, openWide, open)}}, []string{"output"})
	if err != nil {
		return nil, err
	}
	return out[0].data, nil
}

// stitched moves the points and keeps the shoulders and the edge of the
// square where they are.
func (e *Engine) stitched(p *pose, by []float32) ([]float32, error) {
	s, err := e.session("eyes-stitch.onnx")
	if err != nil {
		return nil, err
	}
	to := append([]float32(nil), p.points[:]...)
	for i := range to {
		to[i] += by[i]
	}
	out, err := s.run([]tensor{{"input", []int64{1, shutPoints * 6}, append(append([]float32(nil), p.points[:]...), to...)}}, []string{"output"})
	if err != nil {
		return nil, err
	}
	d := out[0].data
	for i := range to {
		to[i] += d[i]
		if c := i % 3; c < 2 {
			to[i] += d[shutPoints*3+c]
		}
	}
	return to, nil
}

// Shut lets a model close the eyes with these outlines and returns a lid for
// each, with the steps of the blink. It answers errDrawn when the face is not
// one the model can do.
func (e *Engine) Shut(img *image.RGBA, f *Face, eyes [][]Point) ([]*Lid, error) {
	W, H := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	px := func(p Point) [2]float64 { return [2]float64{p[0] * W, p[1] * H} }
	place, down := placeFace(px(f.Eyes[0]), px(f.Eyes[1]), px(f.Mouth), shutSide, 2.9)
	back := place.inverse()
	if tall := eyeHeight(eyes, back, W, H) * 2.9 / shutSide; !(tall > 0 && tall < maxEyeHeight) || down < 24 {
		return nil, errDrawn
	}
	face := image.NewRGBA(image.Rect(0, 0, shutSide, shutSide))
	draw.CatmullRom.Transform(face, f64.Aff3(back), img, img.Rect, draw.Src, nil)
	look := func(m *image.RGBA) []float32 {
		return planes(scaled(m, m.Rect, 256, 256), [3]float32{}, [3]float32{255, 255, 255})
	}
	input := look(face)
	is, err := e.pose(input)
	if err != nil {
		return nil, err
	}
	s, err := e.session("eyes-look.onnx")
	if err != nil {
		return nil, err
	}
	looks, err := s.run([]tensor{{"img", []int64{1, 3, 256, 256}, input}}, []string{"output"})
	if err != nil {
		return nil, err
	}
	painter, err := e.session("eyes-paint.onnx")
	if err != nil {
		return nil, err
	}
	defer e.drop("eyes-paint.onnx") // it is large, and few pictures have two faces
	paint := func(to []float32) (*image.RGBA, error) {
		out, err := painter.run([]tensor{
			{"feature_3d", looks[0].shape, looks[0].data},
			{"kp_driving", []int64{1, shutPoints, 3}, to},
			{"kp_source", []int64{1, shutPoints, 3}, is.points[:]},
		}, []string{"out"})
		if err != nil {
			return nil, err
		}
		m := image.NewRGBA(image.Rect(0, 0, shutSide, shutSide))
		for i := range shutSide * shutSide {
			for c := range 3 {
				m.Pix[4*i+c] = uint8(min(max(out[0].data[c*shutSide*shutSide+i], 0), 1)*255 + 0.5)
			}
			m.Pix[4*i+3] = 255
		}
		return m, nil
	}
	// the shut eyes first: they tell whether the model can do this face
	steps := make([]*image.RGBA, len(blinkSteps))
	for i := len(steps) - 1; i >= 0; i-- {
		by, err := e.closer(is, openWide*float32(1-blinkSteps[i]))
		if err != nil {
			return nil, err
		}
		to, err := e.stitched(is, by)
		if err != nil {
			return nil, err
		}
		if steps[i], err = paint(to); err != nil {
			return nil, err
		}
		if i < len(steps)-1 {
			continue
		}
		now, err := e.pose(look(steps[i]))
		if err != nil {
			return nil, err
		}
		if alike(is, now, by) < minShut {
			return nil, errDrawn
		}
		for _, line := range eyes {
			if leftOpen(face, steps[i], line, back, W, H) > maxOpen {
				return nil, errDrawn
			}
		}
	}
	changed := difference(face, steps[len(steps)-1])
	changed.grow(6)
	changed.blur(4)
	lids := make([]*Lid, len(eyes))
	for i, line := range eyes {
		lids[i] = cutLid(line, face, steps, changed, place, W, H)
	}
	return lids, nil
}

// eyeHeight is the mean height of the eyes in the model's square.
func eyeHeight(eyes [][]Point, back shutPlace, W, H float64) float64 {
	sum := 0.0
	for _, line := range eyes {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range line {
			_, y := back.at(p[0]*W, p[1]*H)
			lo, hi = min(lo, y), max(hi, y)
		}
		sum += hi - lo
	}
	return sum / float64(len(eyes))
}

// leftOpen is the part of an eye that still looks as it did when it was open.
func leftOpen(face, shut *image.RGBA, line []Point, back shutPlace, W, H float64) float64 {
	ring := make([]Point, len(line))
	for i, p := range line {
		ring[i][0], ring[i][1] = back.at(p[0]*W, p[1]*H)
	}
	x0, y0, x1, y1 := span(ring)
	same, all := 0, 0
	for y := max(0, int(y0)); y < min(shutSide, int(y1)+1); y++ {
		for x := max(0, int(x0)); x < min(shutSide, int(x1)+1); x++ {
			if !contains(ring, float64(x)+0.5, float64(y)+0.5) {
				continue
			}
			all++
			i, off := 4*(y*shutSide+x), 0.0
			for c := range 3 {
				off = max(off, math.Abs(float64(face.Pix[i+c])-float64(shut.Pix[i+c])))
			}
			if off < 20 {
				same++
			}
		}
	}
	return float64(same) / float64(max(all, 1))
}

// alike compares how the points around the eyes changed with what was asked.
func alike(from, to *pose, asked []float32) float64 {
	var ab, aa, bb float64
	for _, p := range []int{11, 13, 15, 16, 18} { // the ones around the eyes
		for c := range 3 {
			a, b := float64(to.expression[3*p+c]-from.expression[3*p+c]), float64(asked[3*p+c])
			ab, aa, bb = ab+a*b, aa+a*a, bb+b*b
		}
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return ab / math.Sqrt(aa*bb)
}

// difference marks where closing the eyes changed the picture. Elsewhere the
// picture itself is sharper than what the model made of it.
func difference(a, b *image.RGBA) *Mask {
	m := &Mask{W: a.Rect.Dx(), H: a.Rect.Dy()}
	m.A = make([]float32, m.W*m.H)
	for i := range m.A {
		for c := range 3 {
			m.A[i] = max(m.A[i], float32(math.Abs(float64(a.Pix[4*i+c])-float64(b.Pix[4*i+c])))/255)
		}
	}
	m.blur(2)
	for i, v := range m.A {
		m.A[i] = step(v, 0.025, 0.07)
	}
	m.grow(3)
	m.blur(3)
	return m
}

// cutLid takes the place around one eye out of the steps, and finds how the lid
// gets from the open eye to the first and from each to the next. The mask ends
// softly around the eye.
func cutLid(line []Point, open *image.RGBA, steps []*image.RGBA, mask *Mask, place shutPlace, W, H float64) *Lid {
	x0, y0, x1, y1 := span(line)
	w, asp := x1-x0, W/H
	cx, cy, rx, ry := (x0+x1)/2, (y0+y1)/2, 0.95*w, 0.85*w*asp
	box := Box{max(0, cx-rx), max(0, cy-ry), min(1, cx+rx), min(1, cy+ry)}
	bw, bh := (box[2]-box[0])*W, (box[3]-box[1])*H
	// finer than the model's own pixels only for the soft edges between them
	k := min(1, 1.5/math.Hypot(place[0], place[3]), 640/bw)
	tw, th := max(8, int(bw*k)), max(8, int(bh*k))
	kx, ky := float64(tw)/bw, float64(th)/bh
	into := f64.Aff3{place[0] * kx, place[1] * kx, (place[2] - box[0]*W) * kx, place[3] * ky, place[4] * ky, (place[5] - box[1]*H) * ky}
	l := &Lid{Box: box, Outline: line, Lash: "#000000", Mask: &Mask{W: tw, H: th, A: make([]float32, tw*th)}}
	tile := func(s *image.RGBA) *image.RGBA {
		tile := image.NewRGBA(image.Rect(0, 0, tw, th))
		draw.CatmullRom.Transform(tile, into, s, s.Rect, draw.Src, nil)
		return tile
	}
	last := tile(open)
	for _, s := range steps {
		next := tile(s)
		l.Steps, l.Ways = append(l.Steps, next), append(l.Ways, between(last, next))
		last = next
	}
	back, n := place.inverse(), float64(mask.W)
	for y := range th {
		for x := range tw {
			px, py := box[0]+(float64(x)+0.5)/float64(tw)*(box[2]-box[0]), box[1]+(float64(y)+0.5)/float64(th)*(box[3]-box[1])
			u, v := back.at(px*W, py*H)
			m := float32(0)
			if u >= 0 && v >= 0 && u < n && v < n {
				m = mask.At(u/n, v/n)
			}
			m *= 1 - step(float32(math.Hypot((px-cx)/rx, (py-cy)/ry)), 0.72, 0.97)
			l.Mask.A[y*tw+x] = m
		}
	}
	return l
}
