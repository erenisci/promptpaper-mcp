package vision

import (
	"errors"
	"fmt"
	"image"
	"math"
	"sort"

	"golang.org/x/image/draw"
)

// Eye is one measured eye.
type Eye struct {
	Outline []Point `json:"outline"`
	// Quality is how sure the outline is, 0 to 1.
	Quality float64 `json:"quality"`
	// Closed eyes must not blink.
	Closed bool `json:"closed,omitempty"`
	// Sure means two models agree on the outline.
	Sure bool `json:"sure,omitempty"`
}

// hint is what is known about an eye before it is outlined.
type hint struct {
	at   []Point               // more places in it
	not  []Point               // places beside it, such as the brow over it
	like func(p Point) float32 // how likely a place is eye
	keep func(p Point) bool    // places that never belong to it
	lids []Point               // points on its edge, all around
	core []Point               // the part inside that is eye for sure
}

// Eye outlines the eye around c. half is half its width as a fraction of the
// picture's width. Both may be a little off: it centers on what it found and
// looks again.
func (e *Engine) Eye(img image.Image, c Point, half float64) (*Eye, error) {
	return e.eye(img, c, half, hint{})
}

func (e *Engine) eye(img image.Image, c Point, half float64, know hint) (*Eye, error) {
	asp := float64(img.Bounds().Dx()) / float64(img.Bounds().Dy())
	at, h := c, half
	var eye *Eye
	for look := 0; look < 2; look++ {
		found, err := e.lookAtEye(img, at, h, know)
		if err != nil {
			if eye != nil {
				break
			}
			return nil, err
		}
		if eye != nil && found.Quality < eye.Quality-0.08 {
			break
		}
		eye = found
		x0, y0, x1, y1 := span(eye.Outline)
		to, wide := Point{(x0 + x1) / 2, (y0 + y1) / 2}, (x1-x0)/2
		moved := math.Hypot(to[0]-at[0], (to[1]-at[1])/asp) / h
		if moved < 0.1 && math.Abs(wide/h-1) < 0.1 {
			break
		}
		// something else than the eye that was pointed at
		if math.Hypot(to[0]-c[0], (to[1]-c[1])/asp) > 0.8*half || wide > 1.8*half || wide < 0.5*half {
			break
		}
		at, h = to, wide
	}
	return eye, nil
}

func (e *Engine) lookAtEye(img image.Image, c Point, half float64, know hint) (*Eye, error) {
	b := img.Bounds()
	W, H := float64(b.Dx()), float64(b.Dy())
	hw := half * W // in pixels
	if hw < 3 {
		return nil, fmt.Errorf("the eye at [%.3f, %.3f] is only %.0f pixels wide in this picture: too small to blink", c[0], c[1], 2*hw)
	}
	x, y := c[0]*W, c[1]*H
	// a close look: the eye fills a third of the width
	r := image.Rect(int(x-3.2*hw), int(y-2.4*hw), int(x+3.2*hw), int(y+2.4*hw)).Add(b.Min)
	at := func(dx, dy float64) Point { return Point{(x + dx*hw) / W, (y + dy*hw) / H} }
	var best *Eye
	top := math.Inf(-1)
	const w, h = 512, 384 // of the masks below
	seen := know.seen(img, r, w, h)
	// how far the eye is open is unknown: try three heights
	for _, open := range []float64{0.4, 0.6, 0.85} {
		a, z := at(-1.15, -open), at(1.15, open)
		m, q, err := e.segment(img, r, append([]Point{c, at(-0.55, 0.08), at(0.55, 0.08)}, know.at...), append([]Point{at(0, -open-0.75), at(0, open+0.75)}, know.not...), &Box{a[0], a[1], z[0], z[1]})
		if err != nil {
			return nil, err
		}
		m = m.resized(w, h)
		agree := know.clear(m, img, r, seen)
		// spurs thinner than a tenth of the eye are lashes
		clean := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
		clean.shrink(8)
		clean.grow(8)
		if clean.Cover() < 0.002 {
			clean = m
		}
		if len(know.core) > 0 {
			for i := range clean.A {
				if p := place(img, r, w, h, i); contains(know.core, p[0], p[1]) {
					clean.A[i] = 1
				}
			}
		}
		if agree > sureEye {
			// the face map has no lashes but sharp corners
			for i, v := range seen.A {
				clean.A[i] = max(clean.A[i], v)
			}
		}
		ring := hull(clean)
		if len(ring) < 4 {
			continue
		}
		bb, _ := bounds(clean, 0.5)
		wide := (bb[2] - bb[0]) * float64(r.Dx()) / (2 * hw)
		tall := (bb[3] - bb[1]) * float64(r.Dy()) / (2 * hw)
		score := q - 0.35*math.Abs(math.Log(max(wide, 0.01))) + 0.6*agree
		if score <= top {
			continue
		}
		top = score
		line := make([]Point, len(ring))
		for i, p := range ring {
			line[i] = Point{(float64(r.Min.X-b.Min.X) + p[0]*float64(r.Dx())) / W, (float64(r.Min.Y-b.Min.Y) + p[1]*float64(r.Dy())) / H}
		}
		best = &Eye{Outline: simplify(line, half*0.012, 28), Quality: math.Round(max(0, min(1, score-0.4*agree))*100) / 100, Closed: tall < 0.16*wide, Sure: agree > sureEye}
	}
	if best == nil {
		return nil, fmt.Errorf("no eye found at [%.3f, %.3f]", c[0], c[1])
	}
	return best, nil
}

// round6 orders the points of an eye around its middle.
func round6(ps []Point, asp float64) []Point {
	var c Point
	for _, p := range ps {
		c[0] += p[0] / float64(len(ps))
		c[1] += p[1] / float64(len(ps))
	}
	out := append([]Point(nil), ps...)
	angle := func(p Point) float64 { return math.Atan2((p[1]-c[1])/asp, p[0]-c[0]) }
	sort.Slice(out, func(i, j int) bool { return angle(out[i]) < angle(out[j]) })
	return out
}

// place is where the pixel i of a w x h look at r lies in the picture.
func place(img image.Image, r image.Rectangle, w, h, i int) Point {
	b := img.Bounds()
	x, y := (float64(i%w)+0.5)/float64(w), (float64(i/w)+0.5)/float64(h)
	return Point{(float64(r.Min.X-b.Min.X) + x*float64(r.Dx())) / float64(b.Dx()), (float64(r.Min.Y-b.Min.Y) + y*float64(r.Dy())) / float64(b.Dy())}
}

// seen is the eye as the face map has it: the piece in the middle of the look.
func (k hint) seen(img image.Image, r image.Rectangle, w, h int) *Mask {
	if k.like == nil {
		return nil
	}
	m := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for i := range m.A {
		// near the middle only: the other eye is not far in a side view
		if x := math.Abs((float64(i%w)+0.5)/float64(w) - 0.5); x < 0.23 {
			m.A[i] = step(k.like(place(img, r, w, h, i)), 0.3, 0.7)
		}
	}
	m.shrink(2)
	m.grow(2)
	return m
}

// clear takes away what is no eye, and tells how well the outline agrees
// with the face map, 0 to 1.
func (k hint) clear(m *Mask, img image.Image, r image.Rectangle, seen *Mask) float64 {
	if k.keep != nil {
		for i, v := range m.A {
			if v > 0 && k.keep(place(img, r, m.W, m.H, i)) {
				m.A[i] = 0
			}
		}
	}
	if seen == nil {
		return 0
	}
	both, a, b := 0.0, 1e-6, 1e-6
	for i, v := range m.A {
		both += float64(min(v, seen.A[i]))
		a += float64(v)
		b += float64(seen.A[i])
	}
	if b < 0.15*a || both < 0.6*min(a, b) {
		return 0
	}
	// the outline may add to the map only what lies next to it or between
	// the lids: of a large drawn eye the map often has just the upper half
	near := &Mask{W: m.W, H: m.H, A: append([]float32(nil), seen.A...)}
	near.grow(m.W / 64)
	for i, v := range near.A {
		if p := place(img, r, m.W, m.H, i); v < 1 && contains(k.lids, p[0], p[1]) {
			near.A[i] = 1
		}
	}
	both, a = 0, 0
	for i := range m.A {
		m.A[i] = min(m.A[i], near.A[i])
		both += float64(min(m.A[i], seen.A[i]))
		a += float64(m.A[i])
	}
	return both / (a + b - both)
}

const sureEye = 0.35 // from this overlap on, the two outlines show one eye

// Face is a drawn face: where its features are, and how sure that is.
type Face struct {
	// Chin, Left and Right are the lowest point and the sides of the face;
	// Brow is between the brows, Nose its tip, Mouth the middle of the lips.
	Chin, Left, Right, Brow, Nose, Mouth Point
	// Width in fractions of the picture's width.
	Width float64
	// Eyes holds the center and half width of both.
	Eyes    [2]Point
	EyeHalf [2]float64
	Score   float64
	// Points are the 28 places the model finds: 0-4 the side of the face from
	// ear to chin to ear, 5-7 and 8-10 the brows, 11-16 and 17-22 the eyes,
	// 23 the nose, 24-27 the mouth.
	Points [28]Point
	// Sure is how clearly each of them was seen, 0 to 1.
	Sure [28]float64
}

// leftOut reports whether one of the points names this eye: it is nearer to
// it than to the other one, and within half a face of it.
// errNoSkin: what lies under the eye is not the face.
var errNoSkin = errors.New("what is below it is not the skin of the face: it is partly covered, or its outline missed it")

// errAcross: a closing lid would cut the lock.
var errAcross = errors.New("a lock of hair hangs across it, and a closing lid would cut it")

// skinned tells whether a color can be the skin of this face: it must be
// found on the cheeks, the nose or the brow, and be no patterned cloth that
// hides them while plain skin shows between the eyes.
func (f *Face) skinned(img *image.RGBA) func(c [3]float64) bool {
	W, H := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	a, b := f.Eyes[0], f.Eyes[1]
	dx, dy := (b[0]-a[0])*W, (b[1]-a[1])*H
	type patch struct {
		c      [3]float64
		uneven float64
	}
	// u runs along the eyes from the middle between them, v down the face
	look := func(u, v, r float64) patch {
		var l [3][]float64
		for i := range 121 {
			pu, pv := u+r*float64(i%11-5)/5, v+r*float64(i/11-5)/5
			x, y := int((a[0]+b[0])/2*W+pu*dx-pv*dy), int((a[1]+b[1])/2*H+pu*dy+pv*dx)
			if !(image.Point{X: x, Y: y}).In(img.Rect) {
				continue
			}
			o := img.PixOffset(x, y)
			for n := range l {
				l[n] = append(l[n], float64(img.Pix[o+n]))
			}
		}
		var p patch
		for n := range l {
			var off []float64
			p.c[n] = middleOf(append([]float64(nil), l[n]...), 0.5)
			for _, v := range l[n] {
				off = append(off, math.Abs(v-p.c[n]))
			}
			p.uneven += middleOf(off, 0.6)
		}
		return p
	}
	// on 26 faces the skin below an eye was 0.75 off at most (a cheek in
	// shadow), what was no skin 1.09 and more
	near := func(a, b [3]float64) bool {
		return math.Abs(a[0]-b[0])+math.Abs(a[1]-b[1])+math.Abs(a[2]-b[2]) < 0.9*max(a[0], a[1], a[2], b[0], b[1], b[2], 60)
	}
	between := look(0, 0, 0.1)
	var skin []patch
	for _, at := range [][3]float64{{-0.5, 0.32, 0.08}, {0.5, 0.32, 0.08}, {0, 0.4, 0.08}, {-0.5, 0.6, 0.1}, {0.5, 0.6, 0.1}} {
		if p := look(at[0], at[1], at[2]); near(p.c, between.c) || p.uneven < 2.5*between.uneven+12 {
			skin = append(skin, p)
		}
	}
	skin = append(skin, between)
	return func(c [3]float64) bool {
		for _, p := range skin {
			if near(p.c, c) {
				return true
			}
		}
		return false
	}
}

func (f *Face) leftOut(eye int, not [][]float64) bool {
	for _, p := range not {
		far := func(q Point) float64 { return math.Hypot(p[0]-q[0], p[1]-q[1]) }
		if d := far(f.Eyes[eye]); d < far(f.Eyes[1-eye]) && d < 0.5*f.Width {
			return true
		}
	}
	return false
}

// Face finds the features of the face around c, about size wide (fraction of
// the picture's width). It looks again after centering on what it found, so
// a rough place is enough.
func (e *Engine) Face(img image.Image, c Point, size float64) (*Face, error) {
	const side = 256
	s, err := e.session("face.onnx")
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	W, H := float64(b.Dx()), float64(b.Dy())
	x, y, half := c[0]*W, c[1]*H, size*W*0.625
	var best *Face
	for look := 0; look < 4; look++ {
		if half < 8 {
			return nil, fmt.Errorf("the face at [%.3f, %.3f] is too small", c[0], c[1])
		}
		r := image.Rect(int(x-half), int(y-half), int(x+half), int(y+half)).Add(b.Min)
		out, err := s.run([]tensor{{"img", []int64{1, 3, side, side}, planes(scaled(img, r, side, side), imageMean, imageStd)}}, []string{"heatmap"})
		if err != nil {
			return nil, err
		}
		n, h, w := int(out[0].shape[1]), int(out[0].shape[2]), int(out[0].shape[3])
		if n != 28 {
			return nil, fmt.Errorf("the face model gave %d points, not 28", n)
		}
		var pts [28]Point // in pixels of the picture
		var sure [28]float64
		score, x0, y0, x1, y1 := 0.0, math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for i := range pts {
			map1 := out[0].data[i*w*h : (i+1)*w*h]
			k := 0
			for j, v := range map1 {
				if v > map1[k] {
					k = j
				}
			}
			px, py := float64(k%w), float64(k/w)
			if a, b := k%w, k/w; a > 0 && a < w-1 && b > 0 && b < h-1 {
				px += 0.25 * sign(map1[k+1]-map1[k-1])
				py += 0.25 * sign(map1[k+w]-map1[k-w])
			}
			pts[i] = Point{x - half + (px+0.5)/float64(w)*2*half, y - half + (py+0.5)/float64(h)*2*half}
			sure[i] = float64(map1[k])
			score += sure[i] / 28
			x0, x1, y0, y1 = min(x0, pts[i][0]), max(x1, pts[i][0]), min(y0, pts[i][1]), max(y1, pts[i][1])
		}
		if best == nil || score > best.Score {
			at := func(p Point) Point { return Point{round(p[0] / W), round(p[1] / H)} }
			mid := func(a, b int) Point { return Point{(pts[a][0] + pts[b][0]) / 2, (pts[a][1] + pts[b][1]) / 2} }
			f := &Face{Score: math.Round(score*100) / 100, Left: at(pts[0]), Chin: at(pts[2]), Right: at(pts[4]), Brow: at(mid(7, 8)), Nose: at(pts[23]), Mouth: at(mid(24, 26)), Width: math.Abs(pts[4][0]-pts[0][0]) / W}
			for i, q := range [2][4]int{{11, 13, 12, 15}, {17, 19, 18, 21}} {
				c := mid(q[0], q[1])
				f.Eyes[i] = at(Point{c[0], (pts[q[2]][1] + pts[q[3]][1]) / 2})
				f.EyeHalf[i] = math.Abs(pts[q[1]][0]-pts[q[0]][0]) / 2 / W
			}
			f.Sure = sure
			for i, p := range pts {
				f.Points[i] = at(p)
			}
			best = f
		}
		// center on the face found and look again
		nx, ny, nh := (x0+x1)/2, (y0+y1)/2, max(x1-x0, y1-y0)*0.7
		if math.Abs(nx-x)+math.Abs(ny-y)+math.Abs(nh-half) < 0.04*half {
			break
		}
		x, y, half = nx, ny, nh
	}
	// 32 faces the model knew scored 0.68 and more, 7 it did not know 0.53
	// and less
	if best.Score < 0.6 || !best.orderly(W/H) {
		return nil, errNoFace
	}
	return best, nil
}

// errNoFace means that the face model does not know this kind of face: dots
// for eyes, a mask, a helmet, the back of a head.
var errNoFace = errors.New("no clear face")

// orderly tells whether the points found make a face at all: brow, eyes, nose,
// mouth and chin one after the other, and an ear on either side. On faces the
// model does not know the points lie anywhere, some of them surely.
func (f *Face) orderly(asp float64) bool {
	even := func(p Point) Point { return Point{p[0] * asp, p[1]} }
	mid := func(a, b Point) Point { return Point{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }
	eyes, brow, chin := even(mid(f.Eyes[0], f.Eyes[1])), even(f.Brow), even(f.Chin)
	n := math.Hypot(chin[0]-brow[0], chin[1]-brow[1])
	if n < 1e-6 {
		return false
	}
	u := Point{(chin[0] - brow[0]) / n, (chin[1] - brow[1]) / n}
	down := func(p Point) float64 { return ((p[0]-brow[0])*u[0] + (p[1]-brow[1])*u[1]) / n }
	side := func(p Point) float64 { q := even(p); return ((q[0]-brow[0])*u[1] - (q[1]-brow[1])*u[0]) / n }
	nose, mouth := down(even(f.Nose)), down(even(f.Mouth))
	apart := side(f.Eyes[1]) - side(f.Eyes[0])
	level := math.Abs(down(even(f.Eyes[1])) - down(even(f.Eyes[0])))
	return down(eyes) > -0.1 && nose > down(eyes) && mouth > nose && mouth < 1 &&
		apart > 0 && level < 0.8*apart+0.1 && side(f.Right) > side(f.Left)
}

// plainFace is a face the model does not know, where it was pointed at.
func plainFace(at Point, size, asp float64) *Face {
	h := size * asp
	f := &Face{Nose: at, Brow: Point{at[0], at[1] - 0.25*h}, Mouth: Point{at[0], at[1] + 0.25*h}, Chin: Point{at[0], min(0.99, at[1]+0.5*h)}, Left: Point{at[0] - size/2, at[1]}, Right: Point{at[0] + size/2, at[1]}, Width: size}
	return f
}

func sign(v float32) float64 {
	if v > 0 {
		return 1
	} else if v < 0 {
		return -1
	}
	return 0
}

func span(line []Point) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range line {
		x0, y0, x1, y1 = min(x0, p[0]), min(y0, p[1]), max(x1, p[0]), max(y1, p[1])
	}
	return
}

// Flatten draws a picture without transparency for the models.
func Flatten(img image.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, image.Black, image.Point{}, draw.Src)
	draw.Draw(out, out.Rect, img, b.Min, draw.Over)
	return out
}

// Eye outlines one of the two eyes of the face. The map of the head, if
// there is one, keeps the brow, the glasses and the hair out of it.
func (f *Face) Eye(e *Engine, img image.Image, ft *Features, n int) (*Eye, error) {
	know := hint{keep: f.Keep(img, ft, n)}
	for _, p := range f.Points[5+3*n : 8+3*n] {
		if !f.nearEye(img, n, p) {
			know.not = append(know.not, p)
		}
	}
	know.lids = round6(f.Points[11+6*n:17+6*n], float64(img.Bounds().Dx())/float64(img.Bounds().Dy()))
	if ft == nil {
		// the lid points are all there is: well inside them is eye
		var c Point
		for _, p := range know.lids {
			c[0], c[1] = c[0]+p[0]/6, c[1]+p[1]/6
		}
		for _, p := range know.lids {
			know.core = append(know.core, Point{c[0] + 0.85*(p[0]-c[0]), c[1] + 0.85*(p[1]-c[1])})
		}
	} else {
		know.like = func(p Point) float32 { return ft.At(partEyes, p) }
	}
	eye, err := e.eye(img, f.Eyes[n], f.EyeHalf[n], know)
	if err != nil || !f.knowsLids(n) {
		return eye, err
	}
	over := f.overLid(img, n)
	high := 0.0
	for _, p := range eye.Outline {
		high = max(high, over(p))
	}
	if high < maxOverLid {
		return eye, nil
	}
	// the outline took the hollow between eye and brow along: look again,
	// close to where the lid is
	keep := know.keep
	know.keep = func(p Point) bool { return over(p) > 0.12 || keep != nil && keep(p) }
	if like := know.like; like != nil {
		know.like = func(p Point) float32 {
			if over(p) > 0.12 {
				return 0
			}
			return like(p)
		}
	}
	return e.eye(img, f.Eyes[n], f.EyeHalf[n], know)
}

// maxOverLid is how far above the highest lid point an outline may reach, in
// widths of the eye. Good outlines of 23 eyes stayed under 0.22, the one that
// went up to the brow measured 0.48.
const maxOverLid = 0.3

// knowsLids tells whether the face model is sure of the lid points of an eye.
func (f *Face) knowsLids(n int) bool {
	sum := 0.0
	for _, v := range f.Sure[11+6*n : 17+6*n] {
		sum += v / 6
	}
	return sum >= 0.75
}

// overLid measures how far a place lies above the highest lid point of an
// eye, in widths of the eye and along the tilt of the face.
func (f *Face) overLid(img image.Image, n int) func(p Point) float64 {
	b := img.Bounds()
	asp := float64(b.Dx()) / float64(b.Dy())
	pts := f.Points[11+6*n : 17+6*n]
	ax, ay := pts[0][0]*asp, pts[0][1]
	dx, dy := pts[2][0]*asp-ax, pts[2][1]-ay
	long := max(math.Hypot(dx, dy), 1e-6)
	up := func(p Point) float64 { return (dy*(p[0]*asp-ax) - dx*(p[1]-ay)) / long / long }
	top := math.Inf(-1)
	for _, p := range pts {
		top = max(top, up(p))
	}
	return func(p Point) float64 { return up(p) - top }
}

// Shut reports whether an eye is drawn closed: its lids meet.
func (f *Face) Shut(img image.Image, n int) bool {
	b := img.Bounds()
	at := func(i int) (x, y float64) {
		p := f.Points[11+6*n+i]
		return p[0] * float64(b.Dx()), p[1] * float64(b.Dy())
	}
	ax, ay := at(0)
	bx, by := at(2)
	long := max(math.Hypot(bx-ax, by-ay), 1)
	off := func(i int) float64 { // distance from the line between the corners
		x, y := at(i)
		return ((bx-ax)*(y-ay) - (by-ay)*(x-ax)) / long
	}
	return off(4)-off(1) < 0.15*long
}

// Unclear reports whether neither model is sure there is an eye: a hand or a
// wink confuses them, and a lid drawn there would cover the hand.
func (f *Face) Unclear(ft *Features, n int) bool {
	return ft == nil && !f.knowsLids(n)
}

// Covered tells why an eye cannot be seen: "hair", "glasses", or "" when it
// can.
func (f *Face) Covered(ft *Features, n int) string {
	if ft == nil {
		return ""
	}
	ring := f.eyeRing(ft, n)
	hair := ft.Share(append(partHair[:1:1], partHat...), ring)
	if ft.Share(partEyes, ring) > eyeSeen {
		return ""
	}
	if ft.Share(partGlasses, ring) > 0.6 {
		return "glasses"
	}
	// the white of a drawn eye passes for skin, so some skin means an eye
	if hair > 0.8 || hair > 0.25 && ft.Share(partSkin, ring) < 0.1 {
		return "hair"
	}
	return ""
}

// nearEye reports whether a brow point was put so close to the eye that it
// may be on the lashes.
func (f *Face) nearEye(img image.Image, n int, p Point) bool {
	b := img.Bounds()
	dx, dy := (p[0]-f.Eyes[n][0])*float64(b.Dx()), (p[1]-f.Eyes[n][1])*float64(b.Dy())
	return math.Hypot(dx, dy) < 0.75*f.EyeHalf[n]*float64(b.Dx())
}

// Keep tells which places near an eye must stay as they are when it closes:
// the brow, all that is above it, and glasses.
func (f *Face) Keep(img image.Image, ft *Features, n int) func(p Point) bool {
	b := img.Bounds()
	W, H := float64(b.Dx()), float64(b.Dy())
	// upright coordinates around the eye, so a tilted head has its brow above
	tilt := math.Atan2((f.Eyes[1][1]-f.Eyes[0][1])*H, (f.Eyes[1][0]-f.Eyes[0][0])*W)
	cos, sin := math.Cos(tilt), math.Sin(tilt)
	turn := func(p Point) (x, y float64) {
		dx, dy := (p[0]-f.Eyes[n][0])*W, (p[1]-f.Eyes[n][1])*H
		return dx*cos + dy*sin, dy*cos - dx*sin
	}
	var line []Point // the brow from left to right
	for _, p := range f.Points[5+3*n : 8+3*n] {
		if x, y := turn(p); !f.nearEye(img, n, p) && y < 0 {
			line = append(line, Point{x, y})
		}
	}
	thick := 0.02 * f.Width * W
	return func(p Point) bool {
		if ft != nil && ft.At(partBrows, p) > 0.35 {
			return true
		}
		if len(line) < 2 {
			return false
		}
		x, y := turn(p)
		at := line[0][1]
		for i := 1; i < len(line); i++ {
			if a, b := line[i-1], line[i]; x > a[0] {
				t := min(max((x-a[0])/max(b[0]-a[0], 1), 0), 1)
				at = a[1] + t*(b[1]-a[1])
			}
		}
		return y < at+thick
	}
}
