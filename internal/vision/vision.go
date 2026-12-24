package vision

import (
	"image"
	"math"

	"golang.org/x/image/draw"
)

// tensor is a named block of numbers going into or out of a model.
type tensor struct {
	name  string
	shape []int64
	data  []float32
}

// Point is a place in the picture, in fractions of its width and height.
type Point = [2]float64

// Mask is a soft mask: 0 outside, 1 inside.
type Mask struct {
	W, H int
	A    []float32
}

// At reads the mask at fractions of the picture, smoothly.
func (m *Mask) At(x, y float64) float32 {
	fx, fy := x*float64(m.W)-0.5, y*float64(m.H)-0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	a, b := float32(fx-float64(x0)), float32(fy-float64(y0))
	g := func(i, j int) float32 {
		return m.A[min(max(j, 0), m.H-1)*m.W+min(max(i, 0), m.W-1)]
	}
	return (g(x0, y0)*(1-a)+g(x0+1, y0)*a)*(1-b) + (g(x0, y0+1)*(1-a)+g(x0+1, y0+1)*a)*b
}

// resized samples the mask at another size.
func (m *Mask) resized(w, h int) *Mask {
	if m.W == w && m.H == h {
		return m
	}
	out := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.A[y*w+x] = m.At((float64(x)+0.5)/float64(w), (float64(y)+0.5)/float64(h))
		}
	}
	return out
}

// inside is the point nearest to p that is well within the mask.
func (m *Mask) inside(p Point) Point {
	core := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
	core.shrink(2)
	for _, c := range []*Mask{core, m} {
		best, top := p, math.Inf(1)
		for i, v := range c.A {
			q := Point{(float64(i%m.W) + 0.5) / float64(m.W), (float64(i/m.W) + 0.5) / float64(m.H)}
			if d := math.Hypot(q[0]-p[0], q[1]-p[1]); v > 0.9 && d < top {
				best, top = q, d
			}
		}
		if !math.IsInf(top, 1) {
			return Point{round(best[0]), round(best[1])}
		}
	}
	return p
}

// Cover is the share of the picture inside the mask.
func (m *Mask) Cover() float64 {
	s := 0.0
	for _, v := range m.A {
		s += float64(v)
	}
	return s / float64(len(m.A))
}

// Engine holds the models one job needs. Close it when the job is done: some
// of them take several hundred megabytes of memory.
type Engine struct {
	dir  string
	open map[string]*session
	// the last picture given to the outline model
	seen      image.Image
	seenRect  image.Rectangle
	embedding tensor
}

// New returns an engine, or ErrNotInstalled.
func New() (*Engine, error) {
	if !Installed() {
		return nil, ErrNotInstalled
	}
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	return &Engine{dir: dir, open: map[string]*session{}}, nil
}

// Close frees every model.
func (e *Engine) Close() {
	for _, s := range e.open {
		s.close()
	}
	e.open = map[string]*session{}
	e.seen = nil
}

func (e *Engine) session(file string) (*session, error) {
	if s := e.open[file]; s != nil {
		return s, nil
	}
	s, err := openSession(e.dir, file)
	if err == nil {
		e.open[file] = s
	}
	return s, err
}

func (e *Engine) drop(file string) {
	e.open[file].close()
	delete(e.open, file)
}

// scaled draws the part r of img at w x h; places outside img stay black.
func scaled(img image.Image, r image.Rectangle, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	in := r.Intersect(img.Bounds())
	if in.Empty() {
		return out
	}
	k, l := float64(w)/float64(r.Dx()), float64(h)/float64(r.Dy())
	dst := image.Rect(int(math.Round(float64(in.Min.X-r.Min.X)*k)), int(math.Round(float64(in.Min.Y-r.Min.Y)*l)),
		int(math.Round(float64(in.Max.X-r.Min.X)*k)), int(math.Round(float64(in.Max.Y-r.Min.Y)*l)))
	draw.CatmullRom.Scale(out, dst, img, in, draw.Src, nil)
	return out
}

// planes turns a picture into three planes, (v - mean) / std per channel.
func planes(img *image.RGBA, mean, std [3]float32) []float32 {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	out := make([]float32, 3*w*h)
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride:]
		for x := 0; x < w; x++ {
			for c := 0; c < 3; c++ {
				out[c*w*h+y*w+x] = (float32(row[x*4+c]) - mean[c]) / std[c]
			}
		}
	}
	return out
}

// Depth measures the scene: 1 is near, 0 far away.
func (e *Engine) Depth(img image.Image) (*Mask, error) {
	const file = "depth.onnx"
	s, err := e.session(file)
	if err != nil {
		return nil, err
	}
	defer e.drop(file)
	b := img.Bounds()
	// the model works in cells of 14 pixels, best near 518 on the short side
	k := 518 / float64(min(b.Dx(), b.Dy()))
	side := func(n int) int { return min(max(1, int(math.Round(float64(n)*k/14))), 90) * 14 }
	w, h := side(b.Dx()), side(b.Dy())
	out, err := s.run([]tensor{{"pixel_values", []int64{1, 3, int64(h), int64(w)}, planes(scaled(img, b, w, h), imageMean, imageStd)}}, []string{"predicted_depth"})
	if err != nil {
		return nil, err
	}
	m := &Mask{W: int(out[0].shape[2]), H: int(out[0].shape[1]), A: out[0].data}
	lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, v := range m.A {
		lo, hi = min(lo, v), max(hi, v)
	}
	for i, v := range m.A {
		m.A[i] = (v - lo) / max(hi-lo, 1e-6)
	}
	return m, nil
}

var (
	imageMean = [3]float32{123.675, 116.28, 103.53}
	imageStd  = [3]float32{58.395, 57.12, 57.375}
)

// Character cuts out the drawn people in the foreground, hair and all.
func (e *Engine) Character(img image.Image) (*Mask, error) {
	const file, side = "character.onnx", 1024
	s, err := e.session(file)
	if err != nil {
		return nil, err
	}
	defer e.drop(file)
	// the picture fits a square with black bars
	b := img.Bounds()
	k := side / float64(max(b.Dx(), b.Dy()))
	w, h := max(1, int(float64(b.Dx())*k)), max(1, int(float64(b.Dy())*k))
	ox, oy := (side-w)/2, (side-h)/2
	square := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(square, image.Rect(ox, oy, ox+w, oy+h), scaled(img, b, w, h), image.Point{}, draw.Src)
	out, err := s.run([]tensor{{"img", []int64{1, 3, side, side}, planes(square, [3]float32{}, [3]float32{255, 255, 255})}}, []string{"mask"})
	if err != nil {
		return nil, err
	}
	m := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.A[y*w+x] = step(out[0].data[(y+oy)*side+x+ox], 0.08, 0.9)
		}
	}
	return m, nil
}

func step(v, lo, hi float32) float32 {
	v = min(max((v-lo)/(hi-lo), 0), 1)
	return v * v * (3 - 2*v)
}

// Box is a rectangle in fractions of the picture: left, top, right, bottom.
type Box [4]float64

// Thing outlines the thing at the points, leaving out what is at the points
// in not. The box may be nil. quality is the model's own opinion, 0 to 1.
func (e *Engine) Thing(img image.Image, at, not []Point, box *Box) (m *Mask, quality float64, err error) {
	b := img.Bounds()
	m, quality, err = e.segment(img, b, at, not, box)
	if err != nil {
		return nil, 0, err
	}
	// look again closer when it is small, for a sharp edge
	bb, ok := bounds(m, 0.5)
	if !ok {
		return m, quality, nil
	}
	w, h := bb[2]-bb[0], bb[3]-bb[1]
	if max(w, h) > 0.6 {
		return m, quality, nil
	}
	pad := 0.25 * max(w*float64(b.Dx()), h*float64(b.Dy()))
	r := image.Rect(int(bb[0]*float64(b.Dx())-pad), int(bb[1]*float64(b.Dy())-pad), int(bb[2]*float64(b.Dx())+pad), int(bb[3]*float64(b.Dy())+pad)).Add(b.Min).Intersect(b)
	near, q, err := e.segment(img, r, at, not, &bb)
	if err != nil {
		return nil, 0, err
	}
	// trust the closer look only if it saw the same thing
	k := min(1, 2560/float64(max(b.Dx(), b.Dy())))
	big := &Mask{W: int(float64(b.Dx()) * k), H: int(float64(b.Dy()) * k)}
	big.A = make([]float32, big.W*big.H)
	var both, either float64
	for y := 0; y < big.H; y++ {
		for x := 0; x < big.W; x++ {
			fx, fy := (float64(x)+0.5)/float64(big.W), (float64(y)+0.5)/float64(big.H)
			px, py := fx*float64(b.Dx())+float64(b.Min.X), fy*float64(b.Dy())+float64(b.Min.Y)
			var v float32
			if px >= float64(r.Min.X) && px < float64(r.Max.X) && py >= float64(r.Min.Y) && py < float64(r.Max.Y) {
				v = near.At((px-float64(r.Min.X))/float64(r.Dx()), (py-float64(r.Min.Y))/float64(r.Dy()))
			}
			big.A[y*big.W+x] = v
			far := m.At(fx, fy)
			both += float64(min(v, far))
			either += float64(max(v, far))
		}
	}
	if either > 0 && both/either > 0.7 {
		return big, max(q, quality), nil
	}
	return m, quality, nil
}

// segment asks the outline model about the part r of the picture. Points
// and box are in fractions of the whole picture; the mask covers r.
func (e *Engine) segment(img image.Image, r image.Rectangle, at, not []Point, box *Box) (*Mask, float64, error) {
	enc, err := e.session("segment-encoder.onnx")
	if err != nil {
		return nil, 0, err
	}
	dec, err := e.session("segment-decoder.onnx")
	if err != nil {
		return nil, 0, err
	}
	b := img.Bounds()
	k := 1024 / float64(max(r.Dx(), r.Dy()))
	w, h := max(16, int(math.Round(float64(r.Dx())*k))), max(16, int(math.Round(float64(r.Dy())*k)))
	if e.seen != img || e.seenRect != r {
		pic := scaled(img, r, w, h)
		data := make([]float32, w*h*3)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				for c := 0; c < 3; c++ {
					data[(y*w+x)*3+c] = float32(pic.Pix[y*pic.Stride+x*4+c])
				}
			}
		}
		out, err := enc.run([]tensor{{"input_image", []int64{int64(h), int64(w), 3}, data}}, []string{"image_embeddings"})
		if err != nil {
			return nil, 0, err
		}
		e.seen, e.seenRect, e.embedding = img, r, tensor{"image_embeddings", out[0].shape, out[0].data}
	}
	var coords, labels []float32
	add := func(p Point, label float32) {
		x := (p[0]*float64(b.Dx()) + float64(b.Min.X-r.Min.X)) * float64(w) / float64(r.Dx())
		y := (p[1]*float64(b.Dy()) + float64(b.Min.Y-r.Min.Y)) * float64(h) / float64(r.Dy())
		coords, labels = append(coords, float32(x), float32(y)), append(labels, label)
	}
	for _, p := range at {
		add(p, 1)
	}
	for _, p := range not {
		add(p, 0)
	}
	if box != nil {
		add(Point{box[0], box[1]}, 2)
		add(Point{box[2], box[3]}, 3)
	} else {
		coords, labels = append(coords, 0, 0), append(labels, -1) // the model wants a dummy without a box
	}
	n := int64(len(labels))
	out, err := dec.run([]tensor{
		e.embedding,
		{"point_coords", []int64{1, n, 2}, coords},
		{"point_labels", []int64{1, n}, labels},
		{"mask_input", []int64{1, 1, 256, 256}, make([]float32, 256*256)},
		{"has_mask_input", []int64{1}, []float32{0}},
		{"orig_im_size", []int64{2}, []float32{float32(h), float32(w)}},
	}, []string{"masks", "iou_predictions"})
	if err != nil {
		return nil, 0, err
	}
	m := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for i := range m.A {
		m.A[i] = step(1/(1+float32(math.Exp(float64(-min(max(out[0].data[i], -30), 30))))), 0.3, 0.75)
	}
	return m, float64(out[1].data[0]), nil
}

// bounds is the box around everything above the threshold, in fractions.
func bounds(m *Mask, over float32) (Box, bool) {
	x0, y0, x1, y1 := m.W, m.H, -1, -1
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.A[y*m.W+x] > over {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	w, h := float64(m.W), float64(m.H)
	return Box{float64(x0) / w, float64(y0) / h, float64(x1+1) / w, float64(y1+1) / h}, x1 >= 0
}

// fillSide is the width of the grid Fill marks its hole on, fringe how wide
// fur and loose hair stand out from an outline, in cells of it.
const (
	fillSide = 640
	fringe   = 7
)

// Fill paints over what the mask covers with what may lie behind it and
// returns a new picture.
func (e *Engine) Fill(img image.Image, m *Mask) (*image.RGBA, error) {
	const side = 512
	b := img.Bounds()
	W, H := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, W, H))
	draw.Draw(out, out.Rect, img, b.Min, draw.Src)
	// a little more than the thing: its glow and soft edge must go too
	hole := &Mask{W: fillSide, H: max(1, fillSide*H/W)}
	hole.A = make([]float32, hole.W*hole.H)
	for y := 0; y < hole.H; y++ {
		for x := 0; x < hole.W; x++ {
			if m.At((float64(x)+0.5)/float64(hole.W), (float64(y)+0.5)/float64(hole.H)) > 0.03 {
				hole.A[y*hole.W+x] = 1
			}
		}
	}
	hole.grow(fringe + 3)
	bb, ok := bounds(hole, 0.5)
	if !ok {
		return out, nil
	}
	x0, y0, x1, y1 := bb[0]*float64(W), bb[1]*float64(H), bb[2]*float64(W), bb[3]*float64(H)
	pad := 0.25 * max(x1-x0, y1-y0)
	r := image.Rect(int(x0-pad), int(y0-pad), int(x1+pad), int(y1+pad)).Intersect(out.Rect)
	mask := make([]float32, side*side)
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			if hole.At((float64(r.Min.X)+(float64(x)+0.5)/side*float64(r.Dx()))/float64(W), (float64(r.Min.Y)+(float64(y)+0.5)/side*float64(r.Dy()))/float64(H)) > 0.1 {
				mask[y*side+x] = 1
			}
		}
	}
	small, err := e.paint(scaled(out, r, side, side), mask)
	if err != nil {
		return nil, err
	}
	patch := scaled(small, small.Rect, r.Dx(), r.Dy())
	hole.blur(1)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			a := hole.At((float64(x)+0.5)/float64(W), (float64(y)+0.5)/float64(H))
			if a <= 0 {
				continue
			}
			p, q := out.Pix[out.PixOffset(x, y):], patch.Pix[patch.PixOffset(x-r.Min.X, y-r.Min.Y):]
			for c := 0; c < 3; c++ {
				p[c] = uint8(float32(p[c])*(1-a) + float32(q[c])*a + 0.5)
			}
		}
	}
	return out, nil
}

// paint replaces what the mask marks in a picture of 512 by 512.
func (e *Engine) paint(look *image.RGBA, mask []float32) (*image.RGBA, error) {
	const side = 512
	s, err := e.session("fill.onnx")
	if err != nil {
		return nil, err
	}
	res, err := s.run([]tensor{
		{"image", []int64{1, 3, side, side}, planes(look, [3]float32{}, [3]float32{255, 255, 255})},
		{"mask", []int64{1, 1, side, side}, mask},
	}, []string{"output"})
	if err != nil {
		return nil, err
	}
	small := image.NewRGBA(image.Rect(0, 0, side, side))
	top := float32(0)
	for _, v := range res[0].data {
		top = max(top, v)
	}
	k := float32(1)
	if top <= 2 {
		k = 255 // some exports answer in 0 to 1
	}
	for i := 0; i < side*side; i++ {
		for c := 0; c < 3; c++ {
			small.Pix[i*4+c] = uint8(min(max(res[0].data[c*side*side+i]*k, 0), 255))
		}
		small.Pix[i*4+3] = 255
	}
	return small, nil
}

// grow widens the mask by n pixels.
func (m *Mask) grow(n int) { m.sweep(n, func(a, b float32) float32 { return max(a, b) }) }

// shrink narrows it by n pixels.
func (m *Mask) shrink(n int) { m.sweep(n, func(a, b float32) float32 { return min(a, b) }) }

func (m *Mask) sweep(n int, pick func(a, b float32) float32) {
	tmp := make([]float32, len(m.A))
	line := func(src, dst []float32, count, length, step, stride int) {
		for l := 0; l < count; l++ {
			for i := 0; i < length; i++ {
				v := src[l*stride+i*step]
				for d := max(0, i-n); d <= min(length-1, i+n); d++ {
					v = pick(v, src[l*stride+d*step])
				}
				dst[l*stride+i*step] = v
			}
		}
	}
	line(m.A, tmp, m.H, m.W, 1, m.W)
	line(tmp, m.A, m.W, m.H, m.W, 1)
}

// Smooth prepares a depth map for bending a picture: near things reach a
// little past their edge, so the bend happens behind them, and the steps
// are soft.
func (m *Mask) Smooth() *Mask {
	k := min(1, 640/float64(max(m.W, m.H)))
	out := m.resized(max(1, int(float64(m.W)*k)), max(1, int(float64(m.H)*k)))
	if out == m {
		out = &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
	}
	out.grow(2)
	out.blur(2)
	out.blur(2)
	return out
}

// blur softens the mask by about n pixels.
func (m *Mask) blur(n int) {
	src := append([]float32(nil), m.A...)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			var s, c float32
			for j := max(0, y-n); j <= min(m.H-1, y+n); j++ {
				for i := max(0, x-n); i <= min(m.W-1, x+n); i++ {
					s += src[j*m.W+i]
					c++
				}
			}
			m.A[y*m.W+x] = s / c
		}
	}
}

// Image returns the mask as a grey picture.
func (m *Mask) Image() *image.Gray {
	g := image.NewGray(image.Rect(0, 0, m.W, m.H))
	for i, v := range m.A {
		g.Pix[i] = uint8(min(max(v, 0), 1)*255 + 0.5)
	}
	return g
}
